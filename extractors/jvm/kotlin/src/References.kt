@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.KtFakeSourceElementKind
import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.fir.FirElement
import org.jetbrains.kotlin.fir.correspondingProperty
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.expressions.*
import org.jetbrains.kotlin.fir.diagnostics.FirDiagnosticHolder
import org.jetbrains.kotlin.fir.references.FirErrorNamedReference
import org.jetbrains.kotlin.fir.references.FirResolvedNamedReference
import org.jetbrains.kotlin.fir.resolve.diagnostics.ConeDiagnosticWithCandidates
import org.jetbrains.kotlin.fir.resolve.diagnostics.ConeInapplicableWrongReceiver
import org.jetbrains.kotlin.fir.symbols.FirBasedSymbol
import org.jetbrains.kotlin.fir.symbols.impl.*
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.kotlin.fir.visitors.FirVisitorVoid
import org.jetbrains.kotlin.name.ClassId

/** Reports what the declarations of a file refer to: from the innermost declaration of the model a reference stands in. */
class References(private val source: Source) : FirVisitorVoid() {

    private val targets = Targets(source.session)
    private val seen = HashSet<List<Any>>()
    private var from = ""
    private var kind = "uses"
    /** The type of the parameter being visited if it is a vararg: it is an array of the written one. */
    private var vararg: FirTypeRef? = null
    /** The properties that are such parameters of a constructor. */
    private val varargs = HashSet<FirProperty>()

    fun file() { for (d in source.fir.declarations) member(d) }

    /** Visits a declaration that is not local. One without a key, like an initializer, belongs to the one around it. */
    private fun member(d: FirDeclaration) {
        val outer = from
        if (d is FirMemberDeclaration && d !is FirField && Source.declared(d) || d is FirConstructor) from = Source.key(source.fir, d) ?: from
        when (d) {
            is FirRegularClass -> {
                d.annotations.forEach { it.accept(this) }
                d.typeParameters.forEach { it.accept(this) }
                for (t in d.superTypeRefs) {
                    val symbol = targets.symbol(t.coneTypeOrNull?.lowerBoundIfFlexible()?.classId)
                    val extends = d.classKind == ClassKind.INTERFACE || (symbol as? FirRegularClassSymbol)?.classKind != ClassKind.INTERFACE
                    typed(if (extends) "extends" else "implements") { t.accept(this) }
                }
                for (m in d.declarations) if (Source.declared(m) || m is FirConstructor || m is FirField) member(m)
            }
            is FirConstructor -> {
                d.valueParameters.forEach { p -> if (p.isVararg) p.correspondingProperty?.let(varargs::add) }
                d.annotations.forEach { it.accept(this) }
                for (p in d.valueParameters) {
                    if (p.correspondingProperty != null) p.defaultValue?.accept(this) else p.accept(this)
                }
                d.delegatedConstructor?.accept(this)
                d.body?.accept(this)
            }
            is FirProperty -> {
                if (d in varargs) vararg = d.returnTypeRef
                d.acceptChildren(this)
                vararg = null
            }
            else -> d.acceptChildren(this)
        }
        from = outer
    }

    private fun typed(kind: String, visit: () -> Unit) {
        val outer = this.kind
        this.kind = kind
        visit()
        this.kind = outer
    }

    override fun visitElement(element: FirElement) {
        if (element is FirResolvable && element !is FirAnnotationCall) callee(element, false)
        element.acceptChildren(this)
    }

    override fun visitVariableAssignment(variableAssignment: FirVariableAssignment) {
        val left = variableAssignment.lValue
        if (left is FirDesugaredAssignmentValueReferenceExpression) {   // of ++ and +=, which read it in another place
            (left.expressionRef.value as? FirResolvable)?.let { callee(it, true) }
        } else if (left is FirResolvable) {
            callee(left, true)
            left.acceptChildren(this)
        } else left.accept(this)
        variableAssignment.annotations.forEach { it.accept(this) }
        variableAssignment.rValue.accept(this)
    }

    private fun callee(element: FirResolvable, assigned: Boolean) {
        val reference = element.calleeReference
        // Also a call the compiler does not accept because a library is missing can have only one target.
        if ((reference as? FirDiagnosticHolder)?.diagnostic is ConeInapplicableWrongReceiver) return   // the one of that name is for another type
        val symbol = (reference as? FirResolvedNamedReference)?.resolvedSymbol
            ?: ((reference as? FirErrorNamedReference)?.diagnostic as? ConeDiagnosticWithCandidates)?.let(targets::only)
            ?: return unresolved(element)
        val target = targets.of(symbol, assigned) ?: return
        val at = reference.source ?: (element as FirElement).source ?: return
        // A library is used where its name is written, not where the compiler adds a call or an operator stands.
        if (target.external && !(Source.named(reference) && text(at.startOffset).let { it.isJavaIdentifierStart() || it == '`' })) return
        row(target, at.startOffset, target.kind)
        target.alias?.let { row(it, at.startOffset, "uses") }
    }

    /** A name that the compiler does not know, as far as an import says what it is: of a library that is missing. */
    private fun unresolved(element: FirResolvable) {
        val at = element.calleeReference.source ?: return
        if ((element as? FirQualifiedAccessExpression)?.explicitReceiver != null || !Source.named(element.calleeReference)) return
        val name = source.name(at.startOffset)
        val target = targets.imported(source.fir, listOf(name)) ?: return
        row(target, at.startOffset, if (element is FirFunctionCall && target.external && name.first().isUpperCase()) "new" else "uses")
    }

    private fun text(offset: Int) = source.text.getOrElse(offset) { ' ' }

    override fun visitResolvedQualifier(resolvedQualifier: FirResolvedQualifier) {
        val relative = resolvedQualifier.relativeClassFqName
        if (relative != null && (Source.written(resolvedQualifier) || resolvedQualifier.source?.kind == KtFakeSourceElementKind.ImplicitInvokeCall)) {
            // The outer classes are references too, as far as they are written.
            val names = source.text(resolvedQualifier.source).substringBefore('<').count { it == '.' } + 1
            type(ClassId(resolvedQualifier.packageFqName, relative, false), names, resolvedQualifier.source!!.startOffset, "uses")
        }
        resolvedQualifier.typeArguments.forEach { it.accept(this) }
    }

    override fun visitValueParameter(valueParameter: FirValueParameter) {
        val outer = vararg
        vararg = valueParameter.returnTypeRef.takeIf { valueParameter.isVararg }
        visitElement(valueParameter)
        vararg = outer
    }

    override fun visitErrorTypeRef(errorTypeRef: FirErrorTypeRef) = visitResolvedTypeRef(errorTypeRef)

    override fun visitResolvedTypeRef(resolvedTypeRef: FirResolvedTypeRef) {
        resolvedTypeRef.annotations.forEach { typed("uses") { it.accept(this) } }
        if (!Source.declared(resolvedTypeRef)) return
        val written = resolvedTypeRef.delegatedTypeRef
        if (written !is FirFunctionTypeRef) {
            val whole = resolvedTypeRef.coneType
            val cone = (if (resolvedTypeRef === vararg) whole.varargElementType() else whole)
                .let { if (it is ConeErrorType) null else it.abbreviatedTypeOrSelf.lowerBoundIfFlexible() }
            val names = (written as? FirUserTypeRef)?.qualifier?.size ?: 1
            cone?.classId?.let { type(it, names, resolvedTypeRef.source!!.startOffset, kind) }
            if (cone == null && written is FirUserTypeRef) {
                val path = written.qualifier.map { it.name.asString() }
                row(targets.imported(source.fir, path) ?: targets.unknown(path), resolvedTypeRef.source!!.startOffset, kind)
            }
        }
        typed("uses") { written?.acceptChildren(this) }
    }

    private fun type(id: ClassId, names: Int, offset: Int, kind: String) {
        var outer: ClassId? = id
        var left = names
        while (outer != null && left > 0) {
            targets.of(targets.symbol(outer), false)?.let { row(it, offset, if (outer == id) kind else "uses") }
            outer = outer.outerClassId
            left--
        }
    }

    private fun row(target: Target, offset: Int, kind: String) {
        if (from.isEmpty() || !seen.add(listOf(from, offset, kind, target.fields))) return
        Run.rows.accept(arrayOf("ref", from, kind, source.line(offset).toString()) + target.fields)
    }
}

/**
 * What a reference goes to: in Kotlin ("k", key, key of its class), in the project's Java code
 * ("j", class, member, parameters), in a library ("x", package, class) or not resolved ("u", name).
 */
class Target(val kind: String, vararg fields: String) {
    val fields: List<String> = fields.asList()
    val external get() = fields[0] == "x"
    /** The type alias a constructor is called through. */
    var alias: Target? = null
}

private operator fun Array<String>.plus(l: List<String>): Array<String> = arrayOf(*this, *l.toTypedArray())
