@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.name.ClassId
import org.jetbrains.kotlin.name.StandardClassIds
import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.descriptors.Modality
import org.jetbrains.kotlin.descriptors.Visibilities
import org.jetbrains.kotlin.fir.correspondingProperty
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.declarations.utils.*
import org.jetbrains.kotlin.fir.resolve.ScopeSession
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.org.objectweb.asm.ClassReader
import org.jetbrains.org.objectweb.asm.ClassVisitor
import org.jetbrains.org.objectweb.asm.ClassWriter
import org.jetbrains.org.objectweb.asm.FieldVisitor
import org.jetbrains.org.objectweb.asm.MethodVisitor
import org.jetbrains.org.objectweb.asm.Opcodes.*

const val JVM_RECORD = "kotlin.jvm.JvmRecord"

/** The classes with the functions and properties outside classes. Several files can share one (`@JvmMultifileClass`). */
class Facades {
    private val open = LinkedHashMap<String, Pair<String, ClassWriter>>()

    fun writer(source: Source, name: String): ClassWriter {
        val place = if (source.multifile) name + "@" + Run.module.apply(source.path) else source.path
        return open.getOrPut(place) { source.path + "\n" + name to newClass(name, ACC_PUBLIC or ACC_FINAL or ACC_SUPER, null, "java/lang/Object", emptyList()) }.second
    }

    /**
     * Files with one name in several source sets or modules share the name of this class. javac sees one of them only,
     * so each one gets the members of the others too. Which file a member is from follows from its declarations.
     */
    fun write() {
        val all = open.values.map { (name, writer) -> writer.visitEnd(); name to writer.toByteArray() }
        for ((name, same) in all.groupBy { it.first.substringAfterLast('\n') }) {
            for (own in same) Run.classes.accept(own.first, if (same.size == 1) own.second else union(name, listOf(own) + (same - own)))
        }
    }

    private fun union(name: String, classes: List<Pair<String, ByteArray>>): ByteArray {
        val out = newClass(name, ACC_PUBLIC or ACC_FINAL or ACC_SUPER, null, "java/lang/Object", emptyList())
        val members = HashSet<String>()
        for ((_, bytes) in classes) ClassReader(bytes).accept(object : ClassVisitor(ASM9) {
            override fun visitField(access: Int, name: String, descriptor: String, signature: String?, value: Any?): FieldVisitor? =
                if (members.add(name)) out.visitField(access, name, descriptor, signature, value) else null

            override fun visitMethod(access: Int, name: String, descriptor: String, signature: String?, exceptions: Array<out String>?): MethodVisitor? =
                if (members.add(name + descriptor.substringBefore(')'))) out.visitMethod(access, name, descriptor, signature, exceptions) else null
        }, 0)
        out.visitEnd()
        return out.toByteArray()
    }
}

fun newClass(name: String, access: Int, signature: String?, superName: String, interfaces: List<String>, version: Int = V1_8): ClassWriter =
    ClassWriter(0).also { it.visit(version, access, name, signature, superName, interfaces.toTypedArray()) }

/**
 * Writes the classes of a file as javac needs them (spec FR-052): their types and signatures, without code and
 * without what Java code cannot use. Each member is also reported with the declaration it stands for.
 */
class Stubs(private val source: Source, private val facades: Facades, private val scopes: ScopeSession) {

    private val types = Signatures(source.session)
    private val session = source.session

    fun file() {
        val top = source.fir.declarations
        for (d in top) if (d is FirRegularClass) type(d, internal(d.name.asString()), emptyList(), emptyList())
        if (top.any { it is NamedFunction || it is FirProperty && !it.name.isSpecial }) {
            val name = internal(source.facade)
            val members = Members(source, types, facades.writer(source, name), name, false)
            for (d in top) members.add(d, true)
        }
    }

    private fun internal(name: String) = (if (source.pkg.isEmpty()) "" else source.pkg.replace('.', '/') + "/") + name

    private class Inner(val name: String, val outer: String, val simple: String, val access: Int)

    private fun type(c: FirRegularClass, name: String, outers: List<Inner>, around: List<FirRegularClass>) {
        val supers = c.superTypeRefs.mapNotNull { it.coneTypeOrNull }.filter { it !is ConeErrorType && !it.isAny && it.classId != StandardClassIds.Annotation }
        val isInterface = c.classKind == ClassKind.INTERFACE || c.classKind == ClassKind.ANNOTATION_CLASS
        val (interfaces, classes) = supers.partition { types.kind(it) == ClassKind.INTERFACE }
        val superClass = if (isInterface) null else classes.firstOrNull()?.let(types::superType)
        val mapped = interfaces.map(types::superType).toMutableList()
        if (c.classKind == ClassKind.ANNOTATION_CLASS) mapped += Signatures.Mapped("Ljava/lang/annotation/Annotation;", "Ljava/lang/annotation/Annotation;")
        val self = "L$name;"
        val isRecord = c.annotations.has(JVM_RECORD, session)
        val base = when {
            c.classKind == ClassKind.ENUM_CLASS -> Signatures.Mapped("Ljava/lang/Enum;", "Ljava/lang/Enum<$self>;")
            isRecord -> Signatures.Mapped("Ljava/lang/Record;", "Ljava/lang/Record;")
            else -> superClass ?: Signatures.Mapped("Ljava/lang/Object;", "Ljava/lang/Object;")
        }
        val access = access(c)
        val signature = types.typeParameters(c.typeParameters) + base.signature + mapped.joinToString("") { it.signature }
        val permitted = permitted(c)
        val w = newClass(name, (if (access and ACC_PROTECTED == 0) access else access xor ACC_PROTECTED or ACC_PUBLIC) or (if (isInterface) 0 else ACC_SUPER) or (if (isRecord) ACC_RECORD else 0), signature, base.internalName, mapped.map { it.internalName }, if (isRecord) V16 else if (permitted.isEmpty()) V1_8 else V17)
        for (p in permitted) w.visitPermittedSubclass(p.asString().replace('.', '$'))
        for (o in outers) w.visitInnerClass(o.name, o.outer, o.simple, o.access)
        val nested = c.declarations.filterIsInstance<FirRegularClass>()
        for (n in nested) {
            val inner = Inner(name + "$" + n.name.asString(), name, n.name.asString(), access(n) or (if (n.status.isInner) 0 else ACC_STATIC) or (if (n.visibility == Visibilities.Private) ACC_PRIVATE else 0))
            w.visitInnerClass(inner.name, inner.outer, inner.simple, inner.access)
            type(n, inner.name, outers + inner, listOf(c) + around)
        }
        if (c.classKind == ClassKind.OBJECT && !c.isCompanion) field(w, "INSTANCE", self)
        nested.firstOrNull { it.isCompanion && it.visibility != Visibilities.Private }?.let { field(w, it.name.asString(), "L$name$${it.name.asString()};") }
        val members = Members(source, types, w, name, isInterface)
        members.owner = c
        members.outers = around
        val inherited = Inherited(c, session, scopes, types, members)
        if (isRecord) members.record(c)
        for (d in c.declarations) members.add(d, false)
        for (d in nested.filter { it.isCompanion }.flatMap { it.declarations }) members.fromCompanion(d)
        if (c.classKind == ClassKind.ENUM_CLASS) {
            w.visitMethod(ACC_PUBLIC or ACC_STATIC, "values", "()[$self", null, null)
            w.visitMethod(ACC_PUBLIC or ACC_STATIC, "valueOf", "(Ljava/lang/String;)$self", null, null)
            w.visitMethod(ACC_PUBLIC or ACC_STATIC, "getEntries", "()Lkotlin/enums/EnumEntries;", "()Lkotlin/enums/EnumEntries<$self>;", null)
        }
        if (c.isData && c.classKind != ClassKind.OBJECT) members.data(c)
        inherited.add()
        if (c.classKind == ClassKind.ANNOTATION_CLASS) AnnotationClass(c, session, types).write(w, name) { Run.classes.accept(source.path + "\n" + it.first, it.second) }
        w.visitEnd()
        Run.classes.accept(source.path + "\n" + name, w.toByteArray())
    }

    /**
     * The subclasses of a sealed type, so that a Java switch over them is complete. The compiler names them from JVM
     * target 17 on, which depviewer does not read. Below it a Java class may extend the type, which then has none.
     */
    private fun permitted(c: FirRegularClass): List<ClassId> =
        if (c.modality != Modality.SEALED || c.name.asString() in Run.extended) emptyList() else c.getSealedClassInheritors(session)

    private fun field(w: ClassWriter, name: String, descriptor: String) {
        w.visitField(ACC_PUBLIC or ACC_STATIC or ACC_FINAL, name, descriptor, null, null)
    }

    private fun access(c: FirRegularClass): Int {
        val kind = when (c.classKind) {
            ClassKind.INTERFACE -> ACC_INTERFACE or ACC_ABSTRACT
            ClassKind.ANNOTATION_CLASS -> ACC_INTERFACE or ACC_ABSTRACT or ACC_ANNOTATION
            ClassKind.ENUM_CLASS -> ACC_ENUM or (if (c.declarations.any { it is FirCallableDeclaration && it.modality == Modality.ABSTRACT }) ACC_ABSTRACT else 0)
            else -> when (c.modality) {
                Modality.ABSTRACT, Modality.SEALED -> ACC_ABSTRACT
                Modality.FINAL -> ACC_FINAL
                else -> 0
            }
        }
        return kind or when (c.visibility) {
            Visibilities.Private, Visibilities.PrivateToThis -> 0
            Visibilities.Protected -> ACC_PROTECTED
            else -> ACC_PUBLIC
        }
    }
}
