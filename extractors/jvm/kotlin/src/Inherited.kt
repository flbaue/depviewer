@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class,
    org.jetbrains.kotlin.fir.scopes.ScopeFunctionRequiresPrewarm::class)

package depviewer.kotlin

import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.containingClassLookupTag
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.resolve.ScopeSession
import org.jetbrains.kotlin.fir.resolve.lookupSuperTypes
import org.jetbrains.kotlin.fir.scopes.FirTypeScope
import org.jetbrains.kotlin.fir.scopes.ProcessorAction
import org.jetbrains.kotlin.fir.scopes.processOverriddenFunctions
import org.jetbrains.kotlin.fir.scopes.processOverriddenProperties
import org.jetbrains.kotlin.fir.scopes.unsubstitutedScope
import org.jetbrains.kotlin.fir.symbols.impl.FirCallableSymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirNamedFunctionSymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirPropertySymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirRegularClassSymbol
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.kotlin.fir.unwrapFakeOverrides
import org.jetbrains.kotlin.name.Name

/**
 * What the Kotlin compiler adds to a class because of its supertypes: the members it delegates with `by`, and,
 * where it implements a type that Kotlin has in place of a Java one, the methods of the Java type.
 */
class Inherited(private val c: FirRegularClass, private val session: FirSession, scopes: ScopeSession, private val types: Signatures, private val members: Members) {

    private val scope: FirTypeScope = c.unsubstitutedScope(session, scopes, false, null)
    private val isInterface = c.classKind == ClassKind.INTERFACE
    private val supers = supertypes(c)

    init {
        members.supers = supers.keys
        members.overridesGeneric = ::overridesGeneric
    }

    private fun overridesGeneric(d: FirCallableDeclaration): Boolean {
        if (d !in c.declarations && d.origin != FirDeclarationOrigin.Delegated) return false
        var found = false
        fun look(s: FirCallableSymbol<*>): ProcessorAction {
            val type = s.unwrapFakeOverrides().fir.returnTypeRef.coneTypeOrNull?.lowerBoundIfFlexible()
            found = ((type as? ConeDefinitelyNotNullType)?.original ?: type) is ConeTypeParameterType
            return if (found) ProcessorAction.STOP else ProcessorAction.NEXT
        }
        when (val s = d.symbol) {   // the scope knows what a member overrides once it was asked for the name
            is FirNamedFunctionSymbol -> { scope.processFunctionsByName(s.name) {}; scope.processOverriddenFunctions(s, ::look) }
            is FirPropertySymbol -> { scope.processPropertiesByName(s.name) {}; scope.processOverriddenProperties(s, ::look) }
            else -> {}
        }
        return found
    }

    private val parent = c.superTypeRefs.mapNotNull { it.coneTypeOrNull?.let(types::regular) }.firstOrNull { it.classKind != ClassKind.INTERFACE }
    private val parents: Set<String> = parent?.let { supertypes(it.fir).keys + it.classId.asFqNameString() } ?: emptySet()

    private fun supertypes(of: FirRegularClass): Map<String, ConeClassLikeType> =
        lookupSuperTypes(of, true, true, session, true).filter { it !is ConeErrorType }.associateBy { it.lookupTag.classId.asFqNameString() }

    fun add() {
        if (c.classKind == ClassKind.ANNOTATION_CLASS || c.superTypeRefs.isEmpty()) return
        if (c.declarations.any { it is FirField }) delegated()   // where the object behind `by` is kept
        for (r in RENAMED) if (r.of in supers) renamed(r)
        if (!isInterface) { readOnly(); arrays() }
    }

    private fun delegated() {
        for (name in scope.getCallableNames()) {
            scope.processFunctionsByName(name) { if (it.fir.origin == FirDeclarationOrigin.Delegated && own(it)) members.function(it.fir as NamedFunction, false) }
            scope.processPropertiesByName(name) { s -> (s.fir as? FirProperty)?.let { if (it.origin == FirDeclarationOrigin.Delegated && own(s)) members.accessors(it, false) { true } } }
        }
    }

    private fun own(s: FirCallableSymbol<*>) = s.containingClassLookupTag() == c.symbol.toLookupTag()

    /** A member of a type of Kotlin that Java's type has with another name or with Object as its parameter. */
    private class Renamed(val of: String, val kotlin: String, val java: String, vararg val params: String)

    /** The member under its Kotlin name, and with code the one Java's type has, which calls it. */
    private fun renamed(r: Renamed) {
        val member = find(r) ?: return
        val d = member.fir
        val here = d in c.declarations || d.origin == FirDeclarationOrigin.Delegated && own(member)
        if (!here && (isInterface || r.of in parents && parent?.fir?.origin !is FirDeclarationOrigin.Java && parent?.classId?.asFqNameString() != r.of)) return   // the superclass has them
        val params = r.params.map { Signatures.Mapped(it, it) }
        if (d is NamedFunction) {
            if (r.kotlin == r.java && d.valueParameters.map { types.parameter(it.returnTypeRef.coneType).descriptor } == r.params.toList()) return   // the same method
            if (!here) members.function(d, false)
            members.added(r.java, params, types.result(d.returnTypeRef.coneType), d)
        } else if (d is FirProperty) {
            if (!here) members.accessors(d, false) { true }
            members.added(r.java, params, types.result(d.returnTypeRef.coneType), d)
        }
    }

    private fun find(r: Renamed): FirCallableSymbol<*>? {
        var found: FirCallableSymbol<*>? = null
        val name = Name.identifier(r.kotlin)
        if (r.params.isEmpty() && !r.kotlin.startsWith("to")) scope.processPropertiesByName(name) { s ->
            if (s is FirPropertySymbol && s.fir.receiverParameter == null) scope.processOverriddenProperties(s) { if (it.isOf(r)) found = s; ProcessorAction.NEXT }
        } else scope.processFunctionsByName(name) { s ->
            if (s.fir.valueParameters.size == r.params.size) scope.processOverriddenFunctions(s) { if (it.isOf(r)) found = s; ProcessorAction.NEXT }
        }
        return found
    }

    private fun FirCallableSymbol<*>.isOf(r: Renamed) = containingClassLookupTag()?.classId?.asFqNameString() == r.of

    private fun argument(of: String, i: Int): Signatures.Mapped = supers.getValue(of).typeArguments.getOrNull(i)?.type?.let(types::boxed) ?: ANY

    /** Whether the class is the first to implement the type, and not the one that can be changed. */
    private fun first(type: String, mutable: String) = "kotlin.collections.$type" in supers && "kotlin.collections.$type" !in parents && "kotlin.collections.$mutable" !in supers

    /** The methods that change something, which Java's types have and Kotlin's do not. They only throw. */
    private fun readOnly() {
        if (first("Iterable", "MutableIterable") && !first("List", "MutableList")) members.added("iterator", listOf(), of("java/util/Iterator", argument(ITERABLE, 0)))
        if (first("Collection", "MutableCollection")) {
            val e = argument(COLLECTION, 0)
            members.added("add", listOf(e), BOOLEAN)
            members.added("remove", listOf(ANY), BOOLEAN)
            members.added("addAll", listOf(some(e)), BOOLEAN)
            for (n in listOf("removeAll", "retainAll")) members.added(n, listOf(Signatures.Mapped("Ljava/util/Collection;", "Ljava/util/Collection<*>;")), BOOLEAN)
            members.added("clear", listOf(), VOID)
        }
        if (first("List", "MutableList")) {
            val e = argument(LIST, 0)
            members.added("add", listOf(INT, e), VOID)
            members.added("addAll", listOf(INT, some(e)), BOOLEAN)
            members.added("set", listOf(INT, e), e)
            members.added("remove", listOf(INT), e)
            for (ps in listOf(listOf(), listOf(INT))) members.added("listIterator", ps, of("java/util/ListIterator", e))
            members.added("subList", listOf(INT, INT), of("java/util/List", e))
        }
        if (first("Map", "MutableMap")) {
            val k = argument(MAP, 0)
            val v = argument(MAP, 1)
            members.added("put", listOf(k, v), v)
            members.added("remove", listOf(ANY), v)
            members.added("putAll", listOf(Signatures.Mapped("Ljava/util/Map;", "Ljava/util/Map<+${k.signature}+${v.signature}>;")), VOID)
            members.added("clear", listOf(), VOID)
        }
        if (first("Map.Entry", "MutableMap.MutableEntry")) argument("kotlin.collections.Map.Entry", 1).let { members.added("setValue", listOf(it), it) }
        if (first("ListIterator", "MutableListIterator")) argument("kotlin.collections.ListIterator", 0).let {
            members.added("set", listOf(it), VOID)
            members.added("add", listOf(it), VOID)
        }
        if (first("Iterator", "MutableIterator")) members.added("remove", listOf(), VOID)
    }

    private fun arrays() {
        if (COLLECTION !in supers || COLLECTION in parents) return
        members.added("toArray", listOf(), ANYS)
        members.added("toArray", listOf(Signatures.Mapped(ANYS.descriptor, "[TT;")), Signatures.Mapped(ANYS.descriptor, "[TT;"), typeParameters = "<T:Ljava/lang/Object;>")
    }

    private fun of(type: String, argument: Signatures.Mapped) = Signatures.Mapped("L$type;", "L$type<${argument.signature}>;")

    private fun some(e: Signatures.Mapped) = Signatures.Mapped("Ljava/util/Collection;", "Ljava/util/Collection<+${e.signature}>;")

    private companion object {
        val ANY = Signatures.Mapped("Ljava/lang/Object;", "Ljava/lang/Object;")
        val ANYS = Signatures.Mapped("[Ljava/lang/Object;", "[Ljava/lang/Object;")
        val INT = Signatures.Mapped("I", "I")
        val BOOLEAN = Signatures.Mapped("Z", "Z")
        val VOID = Signatures.Mapped("V", "V")
        const val ITERABLE = "kotlin.collections.Iterable"
        const val COLLECTION = "kotlin.collections.Collection"
        const val LIST = "kotlin.collections.List"
        const val MAP = "kotlin.collections.Map"
        const val OBJECT = "Ljava/lang/Object;"
        val RENAMED = listOf(
            Renamed(COLLECTION, "size", "size"), Renamed(COLLECTION, "contains", "contains", OBJECT),
            Renamed(LIST, "indexOf", "indexOf", OBJECT), Renamed(LIST, "lastIndexOf", "lastIndexOf", OBJECT),
            Renamed("kotlin.collections.MutableCollection", "remove", "remove", OBJECT), Renamed("kotlin.collections.MutableList", "removeAt", "remove", "I"),
            Renamed(MAP, "size", "size"), Renamed(MAP, "keys", "keySet"), Renamed(MAP, "values", "values"), Renamed(MAP, "entries", "entrySet"),
            Renamed(MAP, "containsKey", "containsKey", OBJECT), Renamed(MAP, "containsValue", "containsValue", OBJECT), Renamed(MAP, "get", "get", OBJECT),
            Renamed("kotlin.collections.MutableMap", "remove", "remove", OBJECT),
            Renamed("kotlin.CharSequence", "length", "length"), Renamed("kotlin.CharSequence", "get", "charAt", "I"),
        ) + listOf("Byte", "Short", "Int", "Long", "Float", "Double").map { Renamed("kotlin.Number", "to$it", it.lowercase() + "Value") }
    }
}
