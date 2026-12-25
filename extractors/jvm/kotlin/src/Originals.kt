@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class)

package depviewer.kotlin

import org.jetbrains.kotlin.descriptors.Modality
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.containingClassLookupTag
import org.jetbrains.kotlin.fir.declarations.FirClass
import org.jetbrains.kotlin.fir.declarations.utils.modality
import org.jetbrains.kotlin.fir.delegatedWrapperData
import org.jetbrains.kotlin.fir.originalForSubstitutionOverride
import org.jetbrains.kotlin.fir.resolve.lookupSuperTypes
import org.jetbrains.kotlin.fir.resolve.providers.symbolProvider
import org.jetbrains.kotlin.fir.symbols.impl.FirCallableSymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirIntersectionCallableSymbol
import org.jetbrains.kotlin.fir.unwrapFakeOverridesOrDelegated

/**
 * The declaration in the code that a member stands for which a class inherits or delegates. Where a class has it from
 * several supertypes, it is the one that overrides the others, as the JVM selects it, and not that of the first supertype.
 */
fun original(symbol: FirCallableSymbol<*>, session: FirSession, depth: Int = 0): FirCallableSymbol<*> {
    if (depth > 200) return symbol.unwrapFakeOverridesOrDelegated()
    if (symbol is FirIntersectionCallableSymbol && symbol.intersections.isNotEmpty()) {
        val all = symbol.intersections.map { original(it, session, depth + 1) }.distinct()
        val left = if (all.size == 1) all else all.filter { a -> all.none { b -> b != a && below(b, a, session) } }.ifEmpty { all }
        return left.firstOrNull { it.fir.modality != Modality.ABSTRACT } ?: left.first()
    }
    val next = symbol.originalForSubstitutionOverride ?: symbol.fir.delegatedWrapperData?.wrapped?.symbol ?: return symbol.unwrapFakeOverridesOrDelegated()
    return original(next, session, depth + 1)
}

/** Whether the class of one member is a subclass of that of the other. */
private fun below(a: FirCallableSymbol<*>, b: FirCallableSymbol<*>, session: FirSession): Boolean {
    val of = b.containingClassLookupTag()?.classId ?: return false
    val c = a.containingClassLookupTag()?.classId?.takeIf { it != of }?.let { session.symbolProvider.getClassLikeSymbolByClassId(it) }?.fir as? FirClass ?: return false
    return lookupSuperTypes(c, true, true, session, true).any { it.lookupTag.classId == of }
}
