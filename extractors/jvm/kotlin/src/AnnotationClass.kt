@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class)

package depviewer.kotlin

import org.jetbrains.kotlin.fir.FirElement
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.declarations.FirRegularClass
import org.jetbrains.kotlin.fir.declarations.toAnnotationClassId
import org.jetbrains.kotlin.fir.expressions.FirAnnotation
import org.jetbrains.kotlin.fir.expressions.FirGetClassCall
import org.jetbrains.kotlin.fir.expressions.FirPropertyAccessExpression
import org.jetbrains.kotlin.fir.references.FirResolvedNamedReference
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.kotlin.fir.visitors.FirVisitorVoid
import org.jetbrains.org.objectweb.asm.ClassWriter
import org.jetbrains.org.objectweb.asm.Opcodes.*
import org.jetbrains.org.objectweb.asm.Type

/** What Java's annotations say about an annotation class: where it may stand, how long it is kept and whether it can be repeated. */
class AnnotationClass(private val c: FirRegularClass, private val session: FirSession, private val types: Signatures) {

    private fun annotation(name: String): FirAnnotation? = c.annotations.firstOrNull { it.toAnnotationClassId(session)?.asFqNameString() == name }

    /** The names of the constants in the arguments, such as the targets. */
    private fun constants(a: FirAnnotation): List<String> {
        val out = ArrayList<String>()
        a.argumentMapping.mapping.values.forEach { it.accept(object : FirVisitorVoid() {
            override fun visitElement(element: FirElement) {
                if (element is FirPropertyAccessExpression) (element.calleeReference as? FirResolvedNamedReference)?.let { r -> if (r.name.asString() in KNOWN) out += r.name.asString() }
                element.acceptChildren(this)
            }
        }) }
        return out
    }

    fun write(w: ClassWriter, name: String, container: (Pair<String, ByteArray>) -> Unit) {
        limits(w)
        val repeated = annotation("kotlin.annotation.Repeatable") ?: annotation("java.lang.annotation.Repeatable") ?: annotation("kotlin.jvm.JvmRepeatable") ?: return
        var holder: Type? = null
        repeated.argumentMapping.mapping.values.forEach { it.accept(object : FirVisitorVoid() {
            override fun visitElement(element: FirElement) { element.acceptChildren(this) }
            override fun visitGetClassCall(getClassCall: FirGetClassCall) {
                holder = getClassCall.resolvedType.typeArguments.firstOrNull()?.type?.takeIf { it !is ConeErrorType }?.let { Type.getObjectType(types.internalName(it)) }
            }
        }) }
        if (holder == null) {   // the compiler makes one
            val own = "$name\$Container"
            holder = Type.getObjectType(own)
            val access = ACC_PUBLIC or ACC_INTERFACE or ACC_ABSTRACT or ACC_ANNOTATION
            val made = newClass(own, access, null, "java/lang/Object", listOf("java/lang/annotation/Annotation"))
            for (writer in listOf(w, made)) writer.visitInnerClass(own, name, "Container", access or ACC_STATIC)
            made.visitMethod(ACC_PUBLIC or ACC_ABSTRACT, "value", "()[L$name;", null, null)
            limits(made)
            made.visitEnd()
            container(own to made.toByteArray())
        }
        w.visitAnnotation("Ljava/lang/annotation/Repeatable;", true).run { visit("value", holder); visitEnd() }
    }

    /** Its targets and how long it is kept, which its container shares. */
    private fun limits(w: ClassWriter) {
        val kept = annotation("kotlin.annotation.Retention")?.let(::constants)?.firstOrNull()
        w.visitAnnotation("Ljava/lang/annotation/Retention;", true).run {
            visitEnum("value", "Ljava/lang/annotation/RetentionPolicy;", when (kept) { "SOURCE" -> "SOURCE"; "BINARY" -> "CLASS"; else -> "RUNTIME" })
            visitEnd()
        }
        val targets = annotation("kotlin.annotation.Target") ?: return
        w.visitAnnotation("Ljava/lang/annotation/Target;", true).run {
            visitArray("value").run {
                for (t in constants(targets).mapNotNull(TARGETS::get).toSet()) visitEnum(null, "Ljava/lang/annotation/ElementType;", t)
                visitEnd()
            }
            visitEnd()
        }
    }

    private companion object {
        val TARGETS = mapOf("CLASS" to "TYPE", "ANNOTATION_CLASS" to "ANNOTATION_TYPE", "TYPE_PARAMETER" to "TYPE_PARAMETER", "FIELD" to "FIELD",
            "LOCAL_VARIABLE" to "LOCAL_VARIABLE", "VALUE_PARAMETER" to "PARAMETER", "CONSTRUCTOR" to "CONSTRUCTOR", "FUNCTION" to "METHOD",
            "PROPERTY_GETTER" to "METHOD", "PROPERTY_SETTER" to "METHOD", "TYPE" to "TYPE_USE")
        val KNOWN = TARGETS.keys + setOf("SOURCE", "BINARY", "RUNTIME")
    }
}
