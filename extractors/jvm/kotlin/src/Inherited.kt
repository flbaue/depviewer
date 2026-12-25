@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class,
    org.jetbrains.kotlin.fir.scopes.ScopeFunctionRequiresPrewarm::class)

package depviewer.kotlin

import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.descriptors.Modality
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.containingClassLookupTag
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.declarations.utils.isCompanion
import org.jetbrains.kotlin.fir.declarations.utils.modality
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
        members.overridesObject = ::overridesObject
    }

    private val companion = c.declarations.firstOrNull { it is FirRegularClass && it.isCompanion }?.let { (it as FirRegularClass).symbol.toLookupTag() }

    private fun overridesObject(d: FirCallableDeclaration): Boolean {
        if (d.symbol.containingClassLookupTag().let { it != null && it == companion }) return false
        var found = false
        fun look(s: FirCallableSymbol<*>): ProcessorAction {
            found = s.unwrapFakeOverrides().fir.returnTypeRef.coneTypeOrNull?.isPrimitive == false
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
        if (isInterface && d.modality == Modality.ABSTRACT && !Run.since(2, 4)) return
        val here = d in c.declarations || d.origin == FirDeclarationOrigin.Delegated && own(member)
        if (!here && (isInterface || r.of in parents && parent?.fir?.origin !is FirDeclarationOrigin.Java && parent?.classId?.asFqNameString() != r.of && !narrowed(r, d))) return   // the superclass has them
        val params = r.params.map { Signatures.Mapped(it, it) }
        if (d is NamedFunction) {
            if (r.kotlin == r.java && d.valueParameters.map { types.parameter(it.returnTypeRef.coneType).descriptor } == r.params.toList()) return   // the same method
            if (!here) members.function(d, false)
            val type = d.returnTypeRef.coneType
            members.added(r.java, params, if (type.isPrimitive && r.kotlin == r.java && overridesObject(d)) types.boxed(type) else types.result(type), d)
        } else if (d is FirProperty) {
            if (!here) members.accessors(d, false) { true }
            members.added(r.java, params, types.result(d.returnTypeRef.coneType), d)
        }
    }

    /** Whether the superclass has no method of its own for the member, as its parameter is still any object there. */
    private fun narrowed(r: Renamed, d: FirCallableDeclaration): Boolean {
        if (r.params.toList() != listOf(OBJECT) || d !is NamedFunction) return false
        val argument = parent?.let { supertypes(it.fir) }?.get(r.of)?.typeArguments?.getOrNull(if (r.java == "containsValue") 1 else 0)?.type ?: return false
        return types.parameter(argument).descriptor == OBJECT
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

    private fun type(of: String, i: Int): ConeKotlinType? = supers.getValue(of).typeArguments.getOrNull(i)?.type

    /** A type argument of a supertype, inside another type. */
    private fun argument(of: String, i: Int): Signatures.Mapped = type(of, i)?.let(types::boxed) ?: ANY

    /** The same as the type of a parameter, where a number is not an object. */
    private fun parameter(of: String, i: Int): Signatures.Mapped = type(of, i)?.let { types.parameter(it) } ?: ANY

    /** The same as the type of a result, which has no wildcards. */
    private fun result(of: String, i: Int): Signatures.Mapped = type(of, i)?.let { if (it.isPrimitive || types.manglesResult(it)) types.boxed(it) else types.result(it) } ?: ANY

    /** Whether Java code cannot write the name of a member with the type argument as a parameter or result. */
    private fun mangled(of: String, i: Int) = type(of, i)?.let(types::manglesResult) == true

    /** Whether the class is the first to implement the type, and not the one that can be changed. */
    private fun first(type: String, mutable: String) = "kotlin.collections.$type" in supers && "kotlin.collections.$type" !in parents && "kotlin.collections.$mutable" !in supers

    /** The methods that change something, which Java's types have and Kotlin's do not. They only throw. */
    private fun readOnly() {
        if (first("Iterable", "MutableIterable") && !first("List", "MutableList")) members.added("iterator", listOf(), of("java/util/Iterator", result(ITERABLE, 0)))
        if (first("Collection", "MutableCollection")) {
            if (!mangled(COLLECTION, 0)) members.added("add", listOf(parameter(COLLECTION, 0)), BOOLEAN)
            members.added("remove", listOf(ANY), BOOLEAN)
            members.added("addAll", listOf(some(argument(COLLECTION, 0))), BOOLEAN)
            for (n in listOf("removeAll", "retainAll")) members.added(n, listOf(Signatures.Mapped("Ljava/util/Collection;", "Ljava/util/Collection<*>;")), BOOLEAN)
            members.added("clear", listOf(), VOID)
        }
        if (first("List", "MutableList")) {
            val p = parameter(LIST, 0)
            val e = result(LIST, 0)
            if (!mangled(LIST, 0)) {
                members.added("add", listOf(INT, p), VOID)
                members.added("set", listOf(INT, p), e)
                members.added("remove", listOf(INT), if (p.descriptor.length == 1) p else e)
            }
            members.added("addAll", listOf(INT, some(argument(LIST, 0))), BOOLEAN)
            for (ps in listOf(listOf(), listOf(INT))) members.added("listIterator", ps, of("java/util/ListIterator", e))
            members.added("subList", listOf(INT, INT), of("java/util/List", e))
        }
        if (first("Map", "MutableMap")) {
            val k = argument(MAP, 0)
            val v = argument(MAP, 1)
            if (!mangled(MAP, 0) && !mangled(MAP, 1)) members.added("put", listOf(parameter(MAP, 0), parameter(MAP, 1)), result(MAP, 1))
            members.added("remove", listOf(ANY), if (mangled(MAP, 1)) types.result(type(MAP, 1)!!) else result(MAP, 1))
            members.added("putAll", listOf(Signatures.Mapped("Ljava/util/Map;", "Ljava/util/Map<+${k.signature}+${v.signature}>;")), VOID)
            members.added("clear", listOf(), VOID)
        }
        if (first("Map.Entry", "MutableMap.MutableEntry") && !mangled(ENTRY, 1)) members.added("setValue", listOf(parameter(ENTRY, 1)), result(ENTRY, 1))
        if (first("ListIterator", "MutableListIterator")) {
            if (!mangled(ITERATOR, 0)) for (n in listOf("set", "add")) members.added(n, listOf(parameter(ITERATOR, 0)), VOID)
            members.added("hasNext", listOf(), BOOLEAN)
            members.added("next", listOf(), result(ITERATOR, 0))
        }
        if (first("Iterator", "MutableIterator")) members.added("remove", listOf(), VOID)
    }

    private fun arrays() {
        if (COLLECTION !in supers) return
        val there = arraysOfParent() ?: return
        if (0 !in there) members.added("toArray", listOf(), ANYS)
        if (1 !in there) members.added("toArray", listOf(Signatures.Mapped(ANYS.descriptor, "[TT;")), Signatures.Mapped(ANYS.descriptor, "[TT;"), typeParameters = "<T:Ljava/lang/Object;>")
    }

    /** How many parameters the methods toArray have that the superclasses in Java write, or null if one in Kotlin has both. */
    private fun arraysOfParent(): Set<Int>? {
        val there = HashSet<Int>()
        var p = parent
        while (p != null && COLLECTION in supertypes(p.fir)) {
            if (p.fir.origin !is FirDeclarationOrigin.Java) return null
            p.fir.declarations.forEach { if (it is NamedFunction && it.name.asString() == "toArray") there += it.valueParameters.size }
            p = p.resolvedSuperTypes.mapNotNull(types::regular).firstOrNull { it.classKind != ClassKind.INTERFACE }
        }
        return there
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
        const val ENTRY = "kotlin.collections.Map.Entry"
        const val ITERATOR = "kotlin.collections.ListIterator"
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
