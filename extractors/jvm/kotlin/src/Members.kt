@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class, org.jetbrains.kotlin.fir.declarations.DirectDeclarationsAccess::class)

package depviewer.kotlin

import org.jetbrains.kotlin.KtFakeSourceElementKind
import org.jetbrains.kotlin.KtRealSourceElementKind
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
    /** The classes around it, the nearest one first. */
    var outers: List<FirRegularClass> = emptyList()
    private val isObject get() = owner?.classKind == ClassKind.OBJECT

    fun add(d: FirDeclaration, static: Boolean) {
        when (d) {
            is FirConstructor -> constructor(d)
            is NamedFunction -> if (written(d)) function(d, static || isObject && !owner!!.isCompanion && d.annotations.has(JVM_STATIC, session))
            is FirProperty -> if (!d.name.isSpecial && written(d)) property(d, static)
            is FirEnumEntry -> field(d.name.asString(), "L$name;", null, ACC_PUBLIC or ACC_STATIC or ACC_FINAL or ACC_ENUM, null, d)
            else -> {}
        }
    }

    /** Whether it is not one of the members that the compiler gives an enum, which Stubs writes. */
    private fun written(d: FirDeclaration) = owner?.classKind != ClassKind.ENUM_CLASS || d.source?.kind.let { it is KtRealSourceElementKind || it == KtFakeSourceElementKind.PropertyFromParameter }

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

    /** What Java code sees with `@JvmExposeBoxed`: value classes as classes, under a name it can write. */
    private fun exposes(annotations: List<FirAnnotation>) =
        annotations.has(EXPOSE_BOXED, session) || owner?.annotations?.has(EXPOSE_BOXED, session) == true

    /** Whether the compiler hides a member from Java code. */
    private fun unseen(annotations: List<FirAnnotation>, typeParameters: List<FirTypeParameterRef>) = annotations.has(SYNTHETIC, session) ||
        annotations.constant("kotlin.Deprecated", session, "level") == "HIDDEN" || typeParameters.any { it.symbol.fir.isReified }

    /** Whether type arguments have no wildcards: as the nearest `@JvmSuppressWildcards` around a declaration says. */
    private fun plain(annotations: List<FirAnnotation>): Boolean? = (listOf(annotations) + listOfNotNull(owner).map { it.annotations } + outers.map { it.annotations })
        .firstNotNullOfOrNull { it.flag(WILDCARDS, "suppress", session) }

    private fun jvmName(annotations: List<FirAnnotation>) = annotations.stringArgument("kotlin.jvm.JvmName", session)

    private fun internal(name: String, d: FirMemberDeclaration, visibility: Visibility = d.visibility): String =
        if (visibility != Visibilities.Internal || owner == null || d.annotations.has("kotlin.PublishedApi", session)) name
        else name + "$" + Run.module.apply(source.path).map { if (it.isJavaIdentifierPart()) it else '_' }.joinToString("")

    private fun constructor(d: FirConstructor) {
        val c = owner ?: return
        if (c.classKind != ClassKind.CLASS && c.classKind != ClassKind.ENUM_CLASS) return
        val access = access(d.visibility) ?: return
        val exposed = exposes(d.annotations)
        if (c.classKind == ClassKind.ENUM_CLASS || c.modality == Modality.SEALED || c.status.isValue && !exposed) return
        if (unseen(d.annotations, emptyList())) return
        val outer = if (c.status.isInner) "L" + name.substringBeforeLast('$') + ";" else ""
        overloads(d.valueParameters, d.annotations) { ps ->
            val boxed = ps.any { types.mangles(it.returnTypeRef.coneType) }
            if (!boxed || exposed) method("<init>", access, outer, ps, null, "V", "V", "", d, d.annotations, boxed = boxed)
        }
        // With a default for every parameter there is a constructor without any.
        if (!exposed && !Run.since(2, 5) && d.valueParameters.any { types.mangles(it.returnTypeRef.coneType) }) return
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

    /** A function of the class, also one that the compiler adds. */
    fun function(d: NamedFunction, static: Boolean) {
        val access = access(d.visibility) ?: return
        if (unseen(d.annotations, d.typeParameters)) return
        val receiver = d.receiverParameter?.typeRef?.coneType
        val result = d.returnTypeRef.coneType
        val inValue = owner?.status?.isValue == true && !d.isOverride && !static
        val mangled = receiver != null && types.mangles(receiver) || owner != null && types.manglesResult(result)
        overloads(d.valueParameters, d.annotations) { ps -> function(d, static, access, ps, inValue, mangled || ps.any { types.mangles(it.returnTypeRef.coneType) }) }
    }

    private fun function(d: NamedFunction, static: Boolean, access: Int, ps: List<FirValueParameter>, inValue: Boolean, mangled: Boolean) {
        val named = jvmName(d.annotations)
        val result = d.returnTypeRef.coneType
        val suspend = d.status.isSuspend
        val boxed = (mangled || inValue) && exposes(d.annotations) && !suspend
        if (!boxed && (inValue || mangled && named == null)) return
        val plain = plain(d.annotations)
        val mapped = if (boxed && types.manglesResult(result) || result.isPrimitive && overridesObject(d)) types.boxed(result)
            else types.result(result, d.returnTypeRef.annotations.flag(WILDCARDS, "suppress", session) ?: plain)
        val (descriptor, signature) = when {
            suspend -> "Ljava/lang/Object;" to "Ljava/lang/Object;"
            result.isUnit -> "V" to "V"
            else -> mapped.descriptor to mapped.signature
        }
        val flags = access or (if (static) ACC_STATIC else if (d.modality == Modality.ABSTRACT) ACC_ABSTRACT else if (d.modality == Modality.FINAL && !isInterface) ACC_FINAL else 0)
        val continuation = when {
            !suspend -> null
            plain == true && !result.isPrimitive && !result.isUnit -> "Lkotlin/coroutines/Continuation<" + types.argument(result).signature + ">;"
            plain == true -> "Lkotlin/coroutines/Continuation<" + types.boxed(result).signature + ">;"
            else -> "Lkotlin/coroutines/Continuation<" + types.boxed(result).signature.let { if (it == "Ljava/lang/Object;") it else "-$it" } + ">;"
        }
        val n = (if (boxed) d.annotations.stringArgument(EXPOSE_BOXED, session, "jvmName") else null) ?: named ?: internal(d.name.asString(), d)
        method(n, flags, "", ps, d.receiverParameter?.typeRef?.coneType, descriptor, signature, types.typeParameters(d.typeParameters), d, d.annotations, continuation, plain, boxed)
    }

    /** Whether a member overrides one whose result is no number on the JVM, such as Any or a type parameter: its own is then an object too. */
    var overridesObject: (FirCallableDeclaration) -> Boolean = { false }

    private fun method(name: String, access: Int, outer: String, ps: List<FirValueParameter>, receiver: ConeKotlinType?, result: String, resultSignature: String,
                       typeParameters: String, d: FirDeclaration, annotations: List<FirAnnotation>, continuation: String? = null,
                       plain: Boolean? = plain(annotations), boxed: Boolean = false) {
        val contexts = (d as? FirCallableDeclaration)?.contextParameters.orEmpty().map { parameter(it.returnTypeRef.coneType, plain, boxed) }
        val mapped = contexts + listOfNotNull(receiver).map { parameter(it, plain, boxed) } +
            ps.map { p -> parameter(p.returnTypeRef.coneType, p.returnTypeRef.annotations.flag(WILDCARDS, "suppress", session) ?: plain, boxed)
                .let { if (d is NamedFunction && (d.status.isOverride || owner?.declarations?.contains(d) == false)) asInJava(d.name.asString(), it, p.returnTypeRef.coneType) else it } }
        val last = if (continuation == null) "" else "Lkotlin/coroutines/Continuation;"
        val descriptor = "(" + outer + mapped.joinToString("") { it.descriptor } + last + ")" + result
        if (!done.add(name + descriptor.substringBefore(')'))) return
        val signature = typeParameters + "(" + mapped.joinToString("") { it.signature } + (continuation ?: "") + ")" + resultSignature
        val varargs = if (ps.lastOrNull()?.isVararg == true) ACC_VARARGS else 0
        w.visitMethod(access or varargs, name, descriptor, if (signature == descriptor) null else signature,
            thrown(d, annotations))
        val params = Type.getArgumentTypes(descriptor).drop(if (outer.isEmpty()) 0 else 1).joinToString(",") { it.className }
        report("$name($params)", d)
    }

    /** The names of the supertypes of the class. */
    var supers: Set<String> = emptySet()

    /** A parameter of a method that Java's collections have too: they take any object, and collections of subtypes. */
    private fun asInJava(name: String, p: Signatures.Mapped, type: ConeKotlinType): Signatures.Mapped {
        if ("kotlin.collections.Collection" !in supers && "kotlin.collections.Map" !in supers) return p
        val e by lazy { type.typeArguments.map { a -> a.type?.let { "+" + types.boxed(it).signature } ?: "*" }.joinToString("") }
        return when (p.descriptor + name) {
            "Iremove" -> if ("kotlin.collections.MutableCollection" in supers) types.boxed(type) else p   // remove(int) takes a position
            "Ljava/util/Collection;containsAll", "Ljava/util/Collection;removeAll", "Ljava/util/Collection;retainAll" -> Signatures.Mapped(p.descriptor, "Ljava/util/Collection<*>;")
            "Ljava/util/Collection;addAll", "Ljava/util/Map;putAll" -> Signatures.Mapped(p.descriptor, p.descriptor.dropLast(1) + "<$e>;")
            "Ljava/lang/Object;contains", "Ljava/lang/Object;indexOf", "Ljava/lang/Object;lastIndexOf", "Ljava/lang/Object;containsKey",
            "Ljava/lang/Object;containsValue", "Ljava/lang/Object;remove", "Ljava/lang/Object;get" -> Signatures.Mapped(p.descriptor, p.descriptor)
            else -> p
        }
    }

    private fun parameter(type: ConeKotlinType, plain: Boolean?, boxed: Boolean) = if (boxed && types.mangles(type)) types.boxed(type) else types.parameter(type, plain)

    /** A method that the class has because of a type of Kotlin's library it implements: with code, so that a subclass need not write it. */
    fun added(name: String, params: List<Signatures.Mapped>, result: Signatures.Mapped, d: FirCallableDeclaration? = null, typeParameters: String = "") {
        val descriptor = "(" + params.joinToString("") { it.descriptor } + ")"
        if (!done.add(name + descriptor.dropLast(1))) return
        w.visitMethod(ACC_PUBLIC, name, descriptor + result.descriptor, typeParameters + "(" + params.joinToString("") { it.signature } + ")" + result.signature,
            when {
                !RENAMED_THROWS || d == null -> null
                d is NamedFunction -> thrown(d, d.annotations)
                else -> if (name == "length") thrown(d, (d as? FirProperty)?.getter?.annotations.orEmpty()) else null   // size() has none
            })
        if (d != null) report(name + "(" + Type.getArgumentTypes(descriptor + "V").joinToString(",") { it.className } + ")", d)
    }

    /** Names the declaration that a member stands for: of one that the class inherits or delegates, the original. */
    private fun report(member: String, d: FirDeclaration) {
        val original = (d as? FirCallableDeclaration)?.symbol?.let { s -> original(s, session).takeIf { it != s } }
        val key = if (original == null) Source.key(source.fir, d) else Source.key(Source.file(original), original.fir)
        Run.rows.accept(arrayOf("jvm", source.path, name.replace('/', '.'), member, key ?: return))
    }

    /** The exceptions of `@Throws`, which the compiler does not repeat on a delegated member. */
    private fun thrown(d: FirDeclaration, annotations: List<FirAnnotation>): Array<String> {
        if ((d as? FirCallableDeclaration)?.origin == FirDeclarationOrigin.Delegated) return emptyArray()
        val out = ArrayList<String>()
        for (a in annotations) {
            if (a.toAnnotationClassId(session)?.asFqNameString() !in THROWS) continue
            a.argumentMapping.mapping.values.forEach { it.accept(object : FirVisitorVoid() {
                override fun visitElement(element: FirElement) { element.acceptChildren(this) }
                override fun visitGetClassCall(getClassCall: FirGetClassCall) {
                    getClassCall.resolvedType.typeArguments.firstOrNull()?.type?.takeIf { it !is ConeErrorType }?.let { out += types.internalName(it) }
                }
            }) }
        }
        return out.toTypedArray()
    }

    // ---------------------------------------------------------------- properties

    private fun hasField(d: FirProperty) = d.isConst || d.isLateInit || isJvmField(d)

    private fun isJvmField(d: FirProperty) = d.annotations.has(JVM_FIELD, session) || d.backingField?.annotations?.has(JVM_FIELD, session) == true

    private fun property(d: FirProperty, static: Boolean) {
        // The class around a companion object has its fields. An interface has only copies of the constants.
        if (hasField(d) && (owner?.isCompanion != true || d.isConst && outers.first().classKind.let { it == ClassKind.INTERFACE || it == ClassKind.ANNOTATION_CLASS })) fieldOf(d, static || isObject)
        val all = isObject && owner?.isCompanion != true && d.annotations.has(JVM_STATIC, session)
        accessors(d, static || all) { true }
    }

    private fun fieldOf(d: FirProperty, static: Boolean) {
        if ((d.annotations + d.backingField?.annotations.orEmpty()).has(SYNTHETIC, session)) return
        val access = access(if (d.isLateInit) d.setter?.visibility ?: d.visibility else d.visibility) ?: return
        // Java code can change the field of a var, which then takes what a parameter takes.
        val t = d.returnTypeRef.coneType.let { if (d.isVal) types.result(it, plain(d.annotations)) else types.parameter(it, plain(d.annotations)) }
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
        val n = when (v) { is UInt -> v.toLong(); is ULong -> v.toLong(); is UShort -> v.toLong(); is UByte -> v.toLong(); else -> v as? Number }   // from Kotlin 2.5 on
        return when (descriptor) {
            "I" -> n?.toInt()
            "S" -> n?.toShort()?.toInt()   // an unsigned number can be too big
            "B" -> n?.toByte()?.toInt()
            "J" -> n?.toLong()
            "F" -> n?.toFloat()
            "D" -> n?.toDouble()
            "Z" -> (v as? Boolean)?.let { if (it) 1 else 0 }
            "C" -> (v as? Char)?.code
            else -> v as? String
        }
    }

    fun accessors(d: FirProperty, static: Boolean, wanted: (FirPropertyAccessor?) -> Boolean) {
        if (d.isConst || isJvmField(d)) return
        val type = d.returnTypeRef.coneType
        val receiver = d.receiverParameter?.typeRef?.coneType
        val exposed = exposes(d.annotations + d.getter?.annotations.orEmpty())
        // Of a value class, Java code sees its value.
        if (owner?.status?.isValue == true && !static && !d.isOverride && !exposed && d.source?.kind != KtFakeSourceElementKind.PropertyFromParameter) return
        val name = d.name.asString()
        val flags = if (static) ACC_STATIC else if (d.modality == Modality.ABSTRACT) ACC_ABSTRACT else if (d.modality == Modality.FINAL && !isInterface) ACC_FINAL else 0
        val formal = types.typeParameters(d.typeParameters)
        val plain = plain(d.annotations)
        val boxed = types.manglesResult(type) && owner != null
        val mapped = if (boxed || type.isPrimitive && overridesObject(d)) types.boxed(type) else types.result(type, plain)
        val part = isRecord && d.source?.kind == KtFakeSourceElementKind.PropertyFromParameter
        if (owner?.classKind == ClassKind.ANNOTATION_CLASS) {
            val default = owner!!.declarations.filterIsInstance<FirConstructor>().flatMap { it.valueParameters }.any { it.name == d.name && it.defaultValue != null }
            val value = types.annotationValue(type)
            val m = w.visitMethod(ACC_PUBLIC or ACC_ABSTRACT, name, "()" + value.descriptor, "()" + value.signature, null)
            if (default) m.visitAnnotationDefault().run { visit(null, 0); visitEnd() }
            report("$name()", d)
            return
        }
        val is_ = name.startsWith("is") && name.length > 2 && name[2] !in 'a'..'z'
        val capital = name.replaceFirstChar { if (it in 'a'..'z') it.uppercaseChar() else it }
        val own = if (d.origin == FirDeclarationOrigin.Delegated) emptyList() else d.annotations   // a delegate does not repeat those of the property
        val getter = d.getter
        val named = getter?.let { jvmName(it.annotations) }
        if (wanted(getter) && !unseen(own + getter?.annotations.orEmpty(), d.typeParameters) && (named != null || !boxed || exposed || part)) access(getter?.visibility ?: d.visibility)?.let { a ->
            val shown = if (boxed && !exposed) types.result(type, plain) else mapped
            val n = named ?: internal(if (is_ || isRecord) name else "get$capital", d, getter?.visibility ?: d.visibility)
            method(n, a or flags, "", emptyList(), receiver, shown.descriptor, shown.signature, formal, d, getter?.annotations.orEmpty(), plain = plain)
        }
        val setter = d.setter
        if (!d.isVar || !wanted(setter) || unseen(own + setter?.annotations.orEmpty(), d.typeParameters)) return
        val setName = setter?.let { jvmName(it.annotations) }
        val unboxed = types.mangles(type) && exposes(d.annotations + setter?.annotations.orEmpty())
        if (setName == null && types.mangles(type) && !unboxed) return
        val a = access(setter?.visibility ?: d.visibility) ?: return
        val value = parameter(type, plain, unboxed)
        val from = receiver?.let { types.parameter(it, plain) }
        val descriptor = "(" + (from?.descriptor ?: "") + value.descriptor + ")V"
        val n = setName ?: internal(if (is_) "set" + name.substring(2) else "set$capital", d, setter?.visibility ?: d.visibility)
        if (!done.add(n + descriptor)) return
        w.visitMethod(a or flags, n, descriptor, formal + "(" + (from?.signature ?: "") + value.signature + ")V", thrown(d, setter?.annotations.orEmpty()))
        report(n + "(" + Type.getArgumentTypes(descriptor).joinToString(",") { it.className } + ")", d)
    }

    /** The members of a data class that Java code can call. */
    fun data(c: FirRegularClass) {
        val primary = c.declarations.firstOrNull { it is FirConstructor && it.isPrimary } as? FirConstructor ?: return
        val ps = primary.valueParameters
        ps.forEachIndexed { i, p ->
            val property = p.correspondingProperty ?: return@forEachIndexed
            val t = types.result(p.returnTypeRef.coneType)
            if (!types.manglesResult(p.returnTypeRef.coneType)) access(property.visibility)?.let {
                method("component${i + 1}", it or ACC_FINAL, "", emptyList(), null, t.descriptor, t.signature, "", property, emptyList())
            }
        }
        if (ps.any { types.mangles(it.returnTypeRef.coneType) }) return
        val self = "L$name;"
        val generic = c.typeParameters.filterIsInstance<FirTypeParameter>().joinToString("") { "T" + it.name.asString() + ";" }
        method("copy", ACC_PUBLIC or ACC_FINAL, "", ps, null, self, if (generic.isEmpty()) self else "L$name<$generic>;", "", c, emptyList())
    }

    private val isRecord get() = owner?.annotations?.has(JVM_RECORD, session) == true

    /** The parts of a `@JvmRecord`, for the patterns of Java. */
    fun record(c: FirRegularClass) {
        val primary = c.declarations.firstOrNull { it is FirConstructor && it.isPrimary } as? FirConstructor ?: return
        for (p in primary.valueParameters) types.result(p.returnTypeRef.coneType).let { w.visitRecordComponent(p.name.asString(), it.descriptor, it.signature).visitEnd() }
    }

    private companion object {
        val THROWS = setOf("kotlin.jvm.Throws", "kotlin.Throws")
        const val JVM_STATIC = "kotlin.jvm.JvmStatic"
        const val SYNTHETIC = "kotlin.jvm.JvmSynthetic"
        const val JVM_FIELD = "kotlin.jvm.JvmField"
        const val WILDCARDS = "kotlin.jvm.JvmSuppressWildcards"
        const val EXPOSE_BOXED = "kotlin.jvm.JvmExposeBoxed"
    }
}
