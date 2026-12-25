@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.KtFakeSourceElementKind
import org.jetbrains.kotlin.KtRealSourceElementKind
import org.jetbrains.kotlin.KtSourceElement
import org.jetbrains.kotlin.fir.FirElement
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.moduleData
import org.jetbrains.kotlin.fir.packageFqName
import org.jetbrains.kotlin.fir.resolve.providers.firProvider
import org.jetbrains.kotlin.fir.symbols.FirBasedSymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirCallableSymbol
import org.jetbrains.kotlin.fir.symbols.impl.FirClassLikeSymbol
import org.jetbrains.kotlin.fir.types.FirTypeRef
import org.jetbrains.kotlin.name.ClassId
import org.jetbrains.kotlin.name.FqName
import java.io.File

/** A file under analysis: its text and the keys of what it declares. */
class Source(val fir: FirFile) {
    val path: String = fir.sourceFile?.path ?: ""
    val pkg: String = fir.packageFqName.asString()
    val session = fir.moduleData.session
    /** As the compiler counts its offsets: without a byte order mark, and with \n for each line end. */
    val text: String = File(path).readText().removePrefix("\uFEFF").replace("\r\n", "\n").replace('\r', '\n')
    private val lineStarts = text.indices.filter { it == 0 || text[it - 1] == '\n' }.toIntArray()

    fun line(offset: Int): Int = lineStarts.binarySearch(offset).let { if (it < 0) -it - 1 else it + 1 }

    fun text(e: KtSourceElement?): String =
        if (e == null || e.startOffset < 0 || e.endOffset > text.length) "" else text.substring(e.startOffset, e.endOffset)

    /** The name that starts at an offset. */
    fun name(offset: Int): String =
        if (text[offset] == '`') text.substring(offset + 1, text.indexOf('`', offset + 1)) else text.substring(offset).takeWhile { it.isJavaIdentifierPart() }

    /** The type of a receiver, without the annotations for the receiver itself, as in `@receiver:Mark`. */
    fun receiver(p: FirReceiverParameter?): String {
        val source = p?.typeRef?.source ?: return ""
        val from = p.annotations.mapNotNull { it.source?.endOffset }.filter { it in source.startOffset..source.endOffset }.maxOrNull()
        return if (from == null) type(p.typeRef) else type(text.substring(from, source.endOffset))
    }

    /** A type as it is written, without comments and white space that means nothing. */
    fun type(ref: FirTypeRef?): String = type(text(ref?.source))

    private fun type(s: String): String {
        val out = StringBuilder()
        var i = 0
        while (i < s.length) {
            val next = skipSpace(s, i)
            if (next == i) { out.append(s[i++]); continue }
            if (next < s.length && out.isNotEmpty() && out.last().isJavaIdentifierPart() && s[next].isJavaIdentifierPart()) out.append(' ')
            i = next
        }
        return out.toString()
    }

    /** The JVM name of the class that holds the file's functions and properties. */
    val facade: String = fir.annotations.stringArgument("kotlin.jvm.JvmName", session) ?: facadeName(File(path).name)

    val multifile: Boolean get() = fir.annotations.has("kotlin.jvm.JvmMultifileClass", session)

    companion object {
        fun facadeName(file: String): String {
            val base = file.removeSuffix(".kt").map { if (it.isJavaIdentifierPart()) it else '_' }.joinToString("")
            return (if (base.isEmpty()) "" else if (base[0].isJavaIdentifierStart()) base.replaceFirstChar { it.uppercaseChar() } else "_$base") + "Kt"
        }

        /** The place in s after the white space and comments at i. */
        fun skipSpace(s: String, start: Int): Int {
            var i = start
            while (i < s.length) {
                if (s[i].isWhitespace()) i++
                else if (s.startsWith("//", i)) i = s.indexOf('\n', i).let { if (it < 0) s.length else it }
                else if (s.startsWith("/*", i)) {
                    var depth = 1
                    i += 2
                    while (i < s.length && depth > 0) {
                        if (s.startsWith("/*", i)) { depth++; i += 2 } else if (s.startsWith("*/", i)) { depth--; i += 2 } else i++
                    }
                } else break
            }
            return i
        }

        /** Whether the element stands in the source, and is not one the compiler adds. */
        fun written(e: FirElement?): Boolean = e?.source?.kind == KtRealSourceElementKind

        /** The same for the name in an expression, which has its own kind when the name is all there is. */
        fun named(e: FirElement): Boolean = written(e) || e.source?.kind == KtFakeSourceElementKind.ReferenceInAtomicQualifiedAccess

        /** The same for a declaration or its type, also a property that is a parameter with `val` or `var`. */
        fun declared(e: FirElement): Boolean = written(e) || e.source?.kind == KtFakeSourceElementKind.PropertyFromParameter

        /** The key of a declaration: its file and where it starts. A constructor that is not written has its class's key. */
        fun key(file: FirFile?, declaration: FirDeclaration): String? =
            declaration.source?.let { s -> file?.sourceFile?.path?.let { "$it@${s.startOffset}" } }

        fun file(symbol: FirBasedSymbol<*>): FirFile? {
            val provider = symbol.moduleData.session.firProvider
            return when (symbol) {
                is FirCallableSymbol<*> -> provider.getFirCallableContainerFile(symbol)
                is FirClassLikeSymbol<*> -> provider.getFirClassifierContainerFileIfAny(symbol)
                else -> null
            }
        }
    }
}

fun classId(fqName: String): ClassId = ClassId.topLevel(FqName(fqName))

fun List<org.jetbrains.kotlin.fir.expressions.FirAnnotation>.has(name: String, session: org.jetbrains.kotlin.fir.FirSession): Boolean =
    any { it.toAnnotationClassId(session)?.asFqNameString() == name }

fun List<org.jetbrains.kotlin.fir.expressions.FirAnnotation>.stringArgument(name: String, session: org.jetbrains.kotlin.fir.FirSession, argument: String = "name"): String? =
    firstOrNull { it.toAnnotationClassId(session)?.asFqNameString() == name }?.literal(argument) as? String

/** The name of the constant an annotation has for an argument. */
fun List<org.jetbrains.kotlin.fir.expressions.FirAnnotation>.constant(name: String, session: org.jetbrains.kotlin.fir.FirSession, argument: String): String? =
    firstOrNull { it.toAnnotationClassId(session)?.asFqNameString() == name }?.let { a ->
        val value = a.argumentMapping.mapping[org.jetbrains.kotlin.name.Name.identifier(argument)] as? org.jetbrains.kotlin.fir.expressions.FirPropertyAccessExpression
        (value?.calleeReference as? org.jetbrains.kotlin.fir.references.FirNamedReference)?.name?.asString()
    }

/** What an annotation with one Boolean says, which is true if it is not given; null without the annotation. */
fun List<org.jetbrains.kotlin.fir.expressions.FirAnnotation>.flag(name: String, argument: String, session: org.jetbrains.kotlin.fir.FirSession): Boolean? =
    firstOrNull { it.toAnnotationClassId(session)?.asFqNameString() == name }?.let { it.literal(argument) != false }

private fun org.jetbrains.kotlin.fir.expressions.FirAnnotation.literal(argument: String): Any? =
    (argumentMapping.mapping[org.jetbrains.kotlin.name.Name.identifier(argument)] as? org.jetbrains.kotlin.fir.expressions.FirLiteralExpression)?.value

/** The literal a constant property has, also where it is computed from others. */
fun constantOf(d: FirProperty, session: org.jetbrains.kotlin.fir.FirSession): FirElement? =
    (org.jetbrains.kotlin.fir.expressions.FirExpressionEvaluator.evaluatePropertyInitializer(d, session)
            as? org.jetbrains.kotlin.fir.FirEvaluatorResult.Evaluated)?.result ?: d.initializer
