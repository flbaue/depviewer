@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.containingClassLookupTag
import org.jetbrains.kotlin.fir.correspondingProperty
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.declarations.synthetic.FirSyntheticProperty
import org.jetbrains.kotlin.fir.resolve.diagnostics.ConeAmbiguityError
import org.jetbrains.kotlin.fir.resolve.diagnostics.ConeDiagnosticWithCandidates
import org.jetbrains.kotlin.fir.resolve.providers.symbolProvider
import org.jetbrains.kotlin.fir.scopes.impl.typeAliasConstructorInfo
import org.jetbrains.kotlin.fir.scopes.jvm.computeJvmDescriptor
import org.jetbrains.kotlin.fir.symbols.FirBasedSymbol
import org.jetbrains.kotlin.fir.symbols.impl.*
import org.jetbrains.kotlin.fir.types.ConeErrorType
import org.jetbrains.kotlin.fir.types.classId
import org.jetbrains.kotlin.fir.types.coneType
import org.jetbrains.kotlin.fir.unwrapFakeOverridesOrDelegated
import org.jetbrains.kotlin.load.kotlin.JvmPackagePartSource
import org.jetbrains.kotlin.name.ClassId
import org.jetbrains.kotlin.name.FqName
import org.jetbrains.kotlin.name.Name

/** Names what a symbol stands for, so that the extractor finds its node. */
class Targets(private val session: FirSession) {

    fun symbol(id: ClassId?): FirClassLikeSymbol<*>? = if (id == null || id.isLocal) null else session.symbolProvider.getClassLikeSymbolByClassId(id)

    fun of(symbol: FirBasedSymbol<*>?, assigned: Boolean): Target? = when (symbol) {
        is FirClassLikeSymbol<*> -> type(symbol, "uses")
        is FirCallableSymbol<*> -> callable(symbol, assigned)
        else -> null
    }

    private fun type(symbol: FirClassLikeSymbol<*>, kind: String): Target? {
        val id = symbol.classId
        if (id.isLocal) return null
        Source.key(Source.file(symbol), symbol.fir)?.let { return Target(kind, "k", it, "") }
        return if (symbol.fir.origin is FirDeclarationOrigin.Java.Source) Target(kind, "j", id.asFqNameString(), "", "") else external(id, kind)
    }

    private fun external(id: ClassId, kind: String) =
        Target(kind, "x", id.packageFqName.asString(), id.relativeClassName.asString())

    /** The class that an import gives to a name the compiler does not know, or null if no import has the name. */
    fun imported(file: FirFile, path: List<String>): Target? {
        val import = file.imports.firstOrNull { !it.isAllUnder && (it.aliasName ?: it.importedFqName?.shortNameOrSpecial())?.asString() == path.first() } ?: return null
        return unknown(import.importedFqName!!.pathSegments().map { it.asString() } + path.drop(1))
    }

    /** A name the compiler does not know. By convention the first part with a capital letter is the outermost class. */
    fun unknown(path: List<String>): Target {
        val at = path.indexOfFirst { it.first().isUpperCase() }
        if (at <= 0) return Target("uses", "u", path.last())
        val top = ClassId(FqName(path.take(at).joinToString(".")), FqName(path[at]), false)
        if (symbol(top) != null) {   // the class is known, but not what it is said to contain
            return of(symbol(path.drop(at + 1).runningFold(top) { c, n -> c.createNestedClassId(Name.identifier(n)) }.last { symbol(it) != null }), false)!!
        }
        val nested = path.drop(at + 1).takeWhile { it.first().isUpperCase() && it.any(Char::isLowerCase) }   // not a constant or a function
        return Target("uses", "x", top.packageFqName.asString(), (listOf(path[at]) + nested).joinToString("."))
    }

    /** The only candidate of a call that is not resolved: of several that fit, the one whose types are all known. */
    fun only(d: ConeDiagnosticWithCandidates): FirBasedSymbol<*>? {
        val all = d.candidateSymbols
        if (all.size < 2 || d !is ConeAmbiguityError) return all.singleOrNull()
        return all.singleOrNull { c -> (c.fir as? FirFunction)?.valueParameters?.none { it.returnTypeRef.coneType is ConeErrorType } == true }
    }

    private fun callable(symbol: FirCallableSymbol<*>, assigned: Boolean): Target? {
        val fir = symbol.fir
        if (fir is FirSyntheticProperty) {   // a getter or setter in Java
            val accessor = if (assigned) fir.setter ?: fir.getter else fir.getter
            return callable(accessor.delegate.symbol, false)
        }
        (fir as? FirConstructor)?.typeAliasConstructorInfo?.let { info ->
            return callable(info.originalConstructor.symbol, false)?.also { it.alias = type(info.typeAliasSymbol, "uses") }
        }
        val kind = when (symbol) {
            is FirConstructorSymbol -> "new"
            is FirFunctionSymbol<*> -> "call"
            is FirPropertySymbol, is FirEnumEntrySymbol, is FirFieldSymbol -> "access"
            else -> return null   // a parameter or a backing field
        }
        val original = symbol.unwrapFakeOverridesOrDelegated()
        if (original.fir.origin is FirDeclarationOrigin.SamConstructor) {
            return symbol((original.fir as FirFunction).returnTypeRef.coneType.classId)?.let { type(it, "new") }
        }
        // A static member of a Java class has no class in its type, only in its name.
        val owner = (original.containingClassLookupTag()?.classId ?: original.callableId?.classId)?.let { if (it.isLocal) return null else symbol(it) ?: return external(it, kind) }
        val file = Source.file(original) ?: owner?.let { Source.file(it) }
        if (file != null) {
            val ownerKey = owner?.let { Source.key(file, it.fir) } ?: ""
            val declared = generated(original, owner) ?: original.fir
            return Target(kind, "k", Source.key(file, declared) ?: ownerKey, ownerKey)
        }
        if (owner == null) return library(original, kind)
        if (owner.fir.origin !is FirDeclarationOrigin.Java.Source) return external(owner.classId, kind)
        val name = if (symbol is FirConstructorSymbol) "<init>" else original.name.asString()
        val function = original.fir as? FirFunction
        return Target(kind, "j", owner.classId.asFqNameString(), name, if (function == null) "" else function.computeJvmDescriptor("", false))
    }

    /** The property a data class makes a componentN function of, or its class for another generated member. */
    private fun generated(symbol: FirCallableSymbol<*>, owner: FirClassLikeSymbol<*>?): FirDeclaration? {
        if (symbol.fir.origin is FirDeclarationOrigin.Source) return null
        val type = owner?.fir as? FirRegularClass ?: return null
        val n = symbol.name.asString().removePrefix("component").toIntOrNull() ?: return type
        val constructor = type.declarations.firstOrNull { it is FirConstructor && it.isPrimary } as? FirConstructor
        return constructor?.valueParameters?.getOrNull(n - 1)?.correspondingProperty ?: type
    }

    /** A function or property outside a class, of a library: the class file that holds it, as Java and compiled classes name it. */
    private fun library(symbol: FirCallableSymbol<*>, kind: String): Target? {
        val part = symbol.fir.containerSource as? JvmPackagePartSource ?: return null
        val name = (part.facadeClassName ?: part.className).fqNameForTopLevelClassMaybeWithDollars
        return Target(kind, "x", name.parent().asString(), name.shortName().asString())
    }
}
