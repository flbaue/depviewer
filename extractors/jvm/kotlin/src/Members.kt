@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.descriptors.Modality
import org.jetbrains.kotlin.descriptors.Visibilities
import org.jetbrains.kotlin.descriptors.Visibility
import org.jetbrains.kotlin.fir.FirElement
import org.jetbrains.kotlin.fir.correspondingProperty
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.declarations.utils.*
import org.jetbrains.kotlin.fir.expressions.FirAnnotation
import org.jetbrains.kotlin.fir.expressions.FirGetClassCall
import org.jetbrains.kotlin.fir.expressions.FirLiteralExpression
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.kotlin.fir.visitors.FirVisitorVoid
import org.jetbrains.org.objectweb.asm.ClassWriter
import org.jetbrains.org.objectweb.asm.Opcodes.*
import org.jetbrains.org.objectweb.asm.Type

/** Writes the fields and methods of one class for javac, by the rules of the Kotlin compiler for the JVM. */
class Members(private val source: Source, private val types: Signatures, private val w: ClassWriter, private val name: String, private val isInterface: Boolean) {

    private val session = source.session
    private val done = HashSet<String>()
    /** The class, or null for the functions and properties outside classes. */
    var owner: FirRegularClass? = null
    private val isObject get() = owner?.classKind == ClassKind.OBJECT

    fun add(d: FirDeclaration, static: Boolean) {
        when (d) {
            is FirConstructor -> constructor(d)
            is NamedFunction -> function(d, static || isObject && !owner!!.isCompanion && d.annotations.has(JVM_STATIC, session))
            is FirProperty -> if (!d.name.isSpecial) property(d, static)
            is FirEnumEntry -> field(d.name.asString(), "L$name;", null, ACC_PUBLIC or ACC_STATIC or ACC_FINAL or ACC_ENUM, null, d)
            else -> {}
        }
    }

    /** What a member of the companion object also puts into the class around it. */
    fun fromCompanion(d: FirDeclaration) {
        if (d is NamedFunction && d.annotations.has(JVM_STATIC, session)) function(d, true)
        if (d is FirProperty) {
            if (hasField(d)) fieldOf(d, true)
            val every = d.annotations.has(JVM_STATIC, session)
            accessors(d, true) { every || it?.annotations?.has(JVM_STATIC, session) == true }
        }
    }

    private fun access(v: Visibility): Int? = when (v) {
        Visibilities.Private, Visibilities.PrivateToThis -> null
        Visibilities.Protected -> ACC_PROTECTED
        else -> ACC_PUBLIC
    }

    private fun jvmName(annotations: List<FirAnnotation>) = annotations.stringArgument("kotlin.jvm.JvmName", session)

    private fun internal(name: String, d: FirMemberDeclaration): String =
        if (d.visibility != Visibilities.Internal || owner == null || d.annotations.has("kotlin.PublishedApi", session)) name
        else name + "$" + Run.module.apply(source.path).map { if (it.isJavaIdentifierPart()) it else '_' }.joinToString("")

    private fun constructor(d: FirConstructor) {
        val c = owner ?: return
        if (c.classKind != ClassKind.CLASS && c.classKind != ClassKind.ENUM_CLASS) return
        val access = access(d.visibility) ?: return
        if (c.classKind == ClassKind.ENUM_CLASS || c.modality == Modality.SEALED || c.status.isValue) return
        if (d.valueParameters.any { types.mangles(it.returnTypeRef.coneType) }) return
        val outer = if (c.status.isInner) "L" + name.substringBeforeLast('$') + ";" else ""
        overloads(d.valueParameters, d.annotations) { ps -> method("<init>", access, outer, ps, null, "V", "V", "", d, d.annotations) }
        // With a default for every parameter there is a constructor without any.
        if (d.valueParameters.isNotEmpty() && d.valueParameters.all { it.defaultValue != null }) method("<init>", access, outer, emptyList(), null, "V", "V", "", d, d.annotations)
    }

    private fun overloads(ps: List<FirValueParameter>, annotations: List<FirAnnotation>, write: (List<FirValueParameter>) -> Unit) {
        write(ps)
        if (!annotations.has("kotlin.jvm.JvmOverloads", session)) return
        var left = ps
        while (true) {
            val last = left.indexOfLast { it.defaultValue != null }
            if (last < 0) return
            left = left.filterIndexed { i, _ -> i != last }
            write(left)
        }
    }

    private fun function(d: NamedFunction, static: Boolean) {
        val access = access(d.visibility) ?: return
        if (d.annotations.has("kotlin.jvm.JvmSynthetic", session)) return
        val named = jvmName(d.annotations)
        val receiver = d.receiverParameter?.typeRef?.coneType
        val result = d.returnTypeRef.coneType
        if (named == null && (d.valueParameters.any { types.mangles(it.returnTypeRef.coneType) } || receiver != null && types.mangles(receiver)
                    || owner != null && types.mangles(result))) return
        if (owner?.status?.isValue == true && !d.isOverride) return
        val suspend = d.status.isSuspend
        val mapped = if (d.status.isOverride && result.isPrimitive && overridesGeneric(owner, d.name.asString(), d.valueParameters.size)) types.boxed(result) else types.result(result)
        val (descriptor, signature) = when {
            suspend -> "Ljava/lang/Object;" to "Ljava/lang/Object;"
            result.isUnit -> "V" to "V"
            else -> mapped.descriptor to mapped.signature
        }
        val flags = access or (if (static) ACC_STATIC else if (d.modality == Modality.ABSTRACT) ACC_ABSTRACT else if (d.modality == Modality.FINAL && !isInterface) ACC_FINAL else 0)
        val continuation = if (suspend) "Lkotlin/coroutines/Continuation<-" + types.boxed(result).signature + ">;" else null
        for (n in setOf(named ?: internal(d.name.asString(), d), named ?: builtin(d))) {
            overloads(d.valueParameters, d.annotations) { ps ->
                method(n, flags, "", ps, receiver, descriptor, signature, types.typeParameters(d.typeParameters), d, d.annotations, continuation)
            }
        }
    }

    /** The name of a function that Kotlin's built-in types give another name than Java's. */
    private fun builtin(d: NamedFunction): String {
        val n = d.name.asString()
        if (!d.status.isOverride) return internal(n, d)
        return when (n) {
            "removeAt" -> "remove"
            "toByte", "toShort", "toInt", "toLong", "toFloat", "toDouble" -> n.removePrefix("to").replaceFirstChar { it.lowercaseChar() } + "Value"
            "get" -> if (types.result(d.returnTypeRef.coneType).descriptor == "C") "charAt" else n
            else -> internal(n, d)
        }
    }

    /** Whether a function of a supertype with the name gives a type parameter: the JVM type of the result is then boxed. */
    private fun overridesGeneric(c: FirClass?, name: String, params: Int, depth: Int = 0): Boolean = depth < 20 && c != null &&
        c.superTypeRefs.mapNotNull { it.coneTypeOrNull?.let(types::regular)?.fir }.any { s ->
            s.declarations.any { it is NamedFunction && it.name.asString() == name && it.valueParameters.size == params && it.returnTypeRef.coneTypeOrNull is ConeTypeParameterType }
                || overridesGeneric(s, name, params, depth + 1)
        }

    private fun method(name: String, access: Int, outer: String, ps: List<FirValueParameter>, receiver: ConeKotlinType?, result: String, resultSignature: String,
                       typeParameters: String, d: FirDeclaration, annotations: List<FirAnnotation>, continuation: String? = null) {
        val mapped = listOfNotNull(receiver).map(types::parameter) + ps.map { types.parameter(it.returnTypeRef.coneType) }
        val last = if (continuation == null) "" else "Lkotlin/coroutines/Continuation;"
        val descriptor = "(" + outer + mapped.joinToString("") { it.descriptor } + last + ")" + result
        if (!done.add(name + descriptor.substringBefore(')'))) return
        val signature = typeParameters + "(" + mapped.joinToString("") { it.signature } + (continuation ?: "") + ")" + resultSignature
        val varargs = if (ps.lastOrNull()?.isVararg == true) ACC_VARARGS else 0
        w.visitMethod(access or varargs, name, descriptor, if (signature == descriptor) null else signature, thrown(annotations).toTypedArray())
        val params = Type.getArgumentTypes(descriptor).drop(if (outer.isEmpty()) 0 else 1).joinToString(",") { it.className }
        report("$name($params)", d)
    }

    private fun report(member: String, d: FirDeclaration) {
        Run.rows.accept(arrayOf("jvm", source.path, name.replace('/', '.'), member, Source.key(source.fir, d) ?: return))
    }

    private fun thrown(annotations: List<FirAnnotation>): List<String> {
        val out = ArrayList<String>()
        for (a in annotations) {
            if (a.toAnnotationClassId(session)?.shortClassName?.asString() != "Throws") continue
            a.argumentMapping.mapping.values.forEach { it.accept(object : FirVisitorVoid() {
                override fun visitElement(element: FirElement) { element.acceptChildren(this) }
                override fun visitGetClassCall(getClassCall: FirGetClassCall) {
                    getClassCall.resolvedType.typeArguments.firstOrNull()?.type?.takeIf { it !is ConeErrorType }?.let { out += types.internalName(it) }
                }
            }) }
        }
        return out
    }

    // ---------------------------------------------------------------- properties

    private fun hasField(d: FirProperty) = d.isConst || d.isLateInit || d.annotations.has(JVM_FIELD, session) || d.backingField?.annotations?.has(JVM_FIELD, session) == true

    private fun property(d: FirProperty, static: Boolean) {
        if (hasField(d) && owner?.isCompanion != true) fieldOf(d, static || isObject)
        val all = isObject && owner?.isCompanion != true && d.annotations.has(JVM_STATIC, session)
        accessors(d, static || all) { true }
    }

    private fun fieldOf(d: FirProperty, static: Boolean) {
        val access = access(if (d.isLateInit) d.setter?.visibility ?: d.visibility else d.visibility) ?: return
        val t = types.result(d.returnTypeRef.coneType)
        val value = if (d.isConst) constant(d, t.descriptor) else null
        field(d.name.asString(), t.descriptor, t.signature, access or (if (static) ACC_STATIC else 0) or (if (d.isVal) ACC_FINAL else 0), value, d)
    }

    private fun field(name: String, descriptor: String, signature: String?, access: Int, value: Any?, d: FirDeclaration) {
        if (!done.add(name)) return
        w.visitField(access, name, descriptor, signature.takeIf { it != descriptor }, value)
        report(name, d)
    }

    private fun constant(d: FirProperty, descriptor: String): Any? {
        val v = (constantOf(d, session) as? FirLiteralExpression)?.value
        val n = v as? Number
        return when (descriptor) {
            "I", "S", "B" -> n?.toInt()
            "J" -> n?.toLong()
            "F" -> n?.toFloat()
            "D" -> n?.toDouble()
            "Z" -> (v as? Boolean)?.let { if (it) 1 else 0 }
            "C" -> (v as? Char)?.code
            else -> v as? String
        }
    }

    private fun accessors(d: FirProperty, static: Boolean, wanted: (FirPropertyAccessor?) -> Boolean) {
        if (d.isConst || d.annotations.has(JVM_FIELD, session)) return
        val type = d.returnTypeRef.coneType
        val receiver = d.receiverParameter?.typeRef?.coneType
        if (owner?.status?.isValue == true && !d.isOverride) return
        val name = d.name.asString()
        val flags = if (static) ACC_STATIC else if (d.modality == Modality.ABSTRACT) ACC_ABSTRACT else if (d.modality == Modality.FINAL && !isInterface) ACC_FINAL else 0
        val formal = types.typeParameters(d.typeParameters)
        val mapped = types.result(type)
        if (owner?.classKind == ClassKind.ANNOTATION_CLASS) {
            val default = owner!!.declarations.filterIsInstance<FirConstructor>().flatMap { it.valueParameters }.any { it.name == d.name && it.defaultValue != null }
            val m = w.visitMethod(ACC_PUBLIC or ACC_ABSTRACT, name, "()" + mapped.descriptor, "()" + mapped.signature, null)
            if (default) m.visitAnnotationDefault().run { visit(null, 0); visitEnd() }
            report("$name()", d)
            return
        }
        val is_ = name.startsWith("is") && name.length > 2 && name[2] !in 'a'..'z'
        val capital = name.replaceFirstChar { if (it in 'a'..'z') it.uppercaseChar() else it }
        val getter = d.getter
        val named = getter?.let { jvmName(it.annotations) }
        if (wanted(getter) && (named != null || owner == null || !types.mangles(type))) access(getter?.visibility ?: d.visibility)?.let { a ->
            val names = linkedSetOf(named ?: internal(if (is_) name else "get$capital", d))
            if (d.isOverride && named == null) BUILTIN[name]?.let(names::add)
            for (n in names) method(n, a or flags, "", emptyList(), receiver, mapped.descriptor, mapped.signature, formal, d, getter?.annotations.orEmpty())
        }
        val setter = d.setter
        if (!d.isVar || !wanted(setter)) return
        val setName = setter?.let { jvmName(it.annotations) }
        if (setName == null && types.mangles(type)) return
        val a = access(setter?.visibility ?: d.visibility) ?: return
        val value = types.parameter(type)
        val from = receiver?.let(types::parameter)
        val descriptor = "(" + (from?.descriptor ?: "") + value.descriptor + ")V"
        val n = setName ?: internal(if (is_) "set" + name.substring(2) else "set$capital", d)
        if (!done.add(n + descriptor)) return
        w.visitMethod(a or flags, n, descriptor, formal + "(" + (from?.signature ?: "") + value.signature + ")V", null)
        report(n + "(" + Type.getArgumentTypes(descriptor).joinToString(",") { it.className } + ")", d)
    }

    /** The members of a data class that Java code can call. */
    fun data(c: FirRegularClass) {
        val primary = c.declarations.firstOrNull { it is FirConstructor && it.isPrimary } as? FirConstructor ?: return
        val ps = primary.valueParameters
        ps.forEachIndexed { i, p ->
            val property = p.correspondingProperty ?: return@forEachIndexed
            val t = types.result(p.returnTypeRef.coneType)
            if (!types.mangles(p.returnTypeRef.coneType)) access(property.visibility)?.let {
                method("component${i + 1}", it or ACC_FINAL, "", emptyList(), null, t.descriptor, t.signature, "", property, emptyList())
            }
        }
        if (ps.any { types.mangles(it.returnTypeRef.coneType) }) return
        val self = "L$name;"
        val generic = c.typeParameters.filterIsInstance<FirTypeParameter>().joinToString("") { "T" + it.name.asString() + ";" }
        method("copy", ACC_PUBLIC or ACC_FINAL, "", ps, null, self, if (generic.isEmpty()) self else "L$name<$generic>;", "", c, emptyList())
    }

    private companion object {
        const val JVM_STATIC = "kotlin.jvm.JvmStatic"
        const val JVM_FIELD = "kotlin.jvm.JvmField"
        /** Properties of Kotlin's collections and strings, and the Java methods they are. */
        val BUILTIN = mapOf("size" to "size", "length" to "length", "keys" to "keySet", "values" to "values", "entries" to "entrySet")
    }
}
