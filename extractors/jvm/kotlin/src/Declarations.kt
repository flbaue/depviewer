@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.descriptors.Visibilities
import org.jetbrains.kotlin.fir.correspondingProperty
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.declarations.utils.isCompanion
import org.jetbrains.kotlin.fir.declarations.utils.isConst
import org.jetbrains.kotlin.fir.declarations.utils.visibility

/** Reports the declarations of a file that are nodes of the model, each after the one it is in. */
class Declarations(private val source: Source) {

    fun file() {
        Run.rows.accept(arrayOf("file", source.path, source.pkg, source.facade))
        for (d in source.fir.declarations) declare(d, "", true)
    }

    private fun declare(d: FirDeclaration, owner: String, static: Boolean) {
        if (!Source.declared(d)) return
        when (d) {
            is FirRegularClass -> {
                val key = row(d, owner, kind(d), d.name.asString(), d.classKind == ClassKind.OBJECT)
                for (m in d.declarations) declare(m, key, d.classKind == ClassKind.OBJECT)
            }
            is FirTypeAlias -> row(d, owner, "typealias", d.name.asString(), false)
            is FirConstructor -> row(d, owner, "ctor", "<init>", false, params = d.valueParameters)
            is NamedFunction -> row(d, owner, "method", d.name.asString(), static, source.receiver(d.receiverParameter), d.valueParameters)
            is FirEnumEntry -> row(d, owner, "enumconst", d.name.asString(), true)
            is FirProperty -> if (!d.name.isSpecial) row(d, owner, "field", d.name.asString(), static || d.isConst, source.receiver(d.receiverParameter))
            else -> {}
        }
    }

    private fun kind(c: FirRegularClass) = when (c.classKind) {
        ClassKind.INTERFACE -> "interface"
        ClassKind.ENUM_CLASS -> "enum"
        ClassKind.ANNOTATION_CLASS -> "annotation"
        ClassKind.OBJECT -> "object"
        else -> "class"
    }

    /** One declaration: key, owner's key, kind, name, visibility, static, line, lines, receiver, parameter types. */
    private fun row(d: FirMemberDeclaration, owner: String, kind: String, name: String, static: Boolean,
                    receiver: String = "", params: List<FirValueParameter> = emptyList()): String {
        val key = Source.key(source.fir, d)!!
        val s = d.source!!
        val start = source.line(Head.start(source.text, s.startOffset, s.endOffset))
        val vis = when (d.visibility) {
            Visibilities.Private, Visibilities.PrivateToThis -> "-"
            Visibilities.Protected -> "#"
            Visibilities.Internal -> "~"
            else -> "+"
        }
        val row = mutableListOf("decl", key, owner, kind, name, vis, if (static) "1" else "", start.toString(),
            (source.line(maxOf(s.startOffset, s.endOffset - 1)) - start + 1).toString(), receiver)
        params.mapTo(row) { source.type(it.returnTypeRef) }
        Run.rows.accept(row.toTypedArray())
        return key
    }
}

/** Finds where a declaration starts after its comments, annotations and modifiers. */
object Head {
    private val modifiers = setOf("public", "private", "protected", "internal", "open", "abstract", "final", "sealed", "override",
        "data", "inner", "enum", "annotation", "companion", "const", "lateinit", "suspend", "inline", "infix", "operator", "tailrec",
        "external", "expect", "actual", "value", "noinline", "crossinline", "vararg")

    fun start(text: String, from: Int, to: Int): Int {
        var i = from
        while (true) {
            i = Source.skipSpace(text, i)
            if (i >= to) return from
            if (text[i] == '@') { i = annotation(text, i, to); continue }
            if (text.startsWith("context", i)) {
                val open = Source.skipSpace(text, i + 7)
                if (open < to && text[open] == '(') { i = close(text, open, to); continue }
            }
            var end = i
            while (end < to && text[end].isJavaIdentifierPart()) end++
            val next = Source.skipSpace(text, end)
            if (text.substring(i, end) !in modifiers || next >= to || !text[next].isJavaIdentifierStart() && text[next] !in "`@") return i
            i = end
        }
    }

    private fun annotation(text: String, at: Int, to: Int): Int {
        var i = at + 1
        while (i < to && (text[i].isJavaIdentifierPart() || text[i] in ".:`")) i++
        if (i < to && text[i] == '<') i = close(text, i, to)
        return if (i < to && text[i] in "([") close(text, i, to) else maxOf(i, at + 1)
    }

    /** The place after the bracket that closes the one at i, over strings and comments. */
    private fun close(text: String, start: Int, to: Int): Int {
        var depth = 0
        var i = start
        while (i < to) {
            val c = text[i]
            if (text.startsWith("//", i) || text.startsWith("/*", i)) { i = Source.skipSpace(text, i); continue }
            if (text.startsWith("\"\"\"", i)) { i = text.indexOf("\"\"\"", i + 3).let { if (it < 0) to else it + 3 }; continue }
            if (c == '"' || c == '\'') {
                i++
                while (i < to && text[i] != c) i += if (text[i] == '\\') 2 else 1
            } else if (c in "([<{") depth++
            else if (c in ")]}" || c == '>' && text[i - 1] != '-') { if (--depth == 0) return i + 1 }
            i++
        }
        return to
    }
}
