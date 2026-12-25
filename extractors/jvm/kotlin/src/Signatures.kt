@file:OptIn(org.jetbrains.kotlin.fir.symbols.SymbolInternals::class)

package depviewer.kotlin

import org.jetbrains.kotlin.codegen.signature.BothSignatureWriter
import org.jetbrains.kotlin.descriptors.ClassKind
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.backend.jvm.FirJvmTypeMapper
import org.jetbrains.kotlin.fir.declarations.*
import org.jetbrains.kotlin.fir.resolve.fullyExpandedType
import org.jetbrains.kotlin.fir.resolve.providers.symbolProvider
import org.jetbrains.kotlin.fir.resolve.substitution.AbstractConeSubstitutor
import org.jetbrains.kotlin.fir.symbols.impl.FirRegularClassSymbol
import org.jetbrains.kotlin.fir.types.*
import org.jetbrains.kotlin.load.kotlin.TypeMappingMode
import org.jetbrains.kotlin.load.kotlin.getOptimalModeForReturnType
import org.jetbrains.kotlin.load.kotlin.getOptimalModeForValueParameter
import org.jetbrains.kotlin.types.Variance
import org.jetbrains.org.objectweb.asm.Type

/** The JVM types and generic signatures of Kotlin types, from the mapping the compiler generates code with. */
class Signatures(private val session: FirSession) {

    private val mapper = FirJvmTypeMapper(session)

    /** A type as class files name it: its descriptor and its generic signature. */
    class Mapped(val descriptor: String, val signature: String) {
        val internalName: String get() = descriptor.substring(1, descriptor.length - 1)
    }

    private fun map(type: ConeKotlinType, mode: TypeMappingMode): Mapped {
        val writer = BothSignatureWriter(BothSignatureWriter.Mode.TYPE)
        // A type of Java code is a range. Its lower end has the wildcards. A number stays a range, as it is an object.
        val given = type.lowerBoundIfFlexible().takeIf { it.typeArguments.isNotEmpty() } ?: type
        val descriptor = mapper.mapType(known.substituteOrSelf(given), mode, writer).descriptor
        return Mapped(descriptor, writer.makeJavaGenericSignature() ?: descriptor)
    }

    /** What the compiler could not resolve is Object, so that Java code can use the rest of a declaration. So is a local class. */
    private val known = object : AbstractConeSubstitutor(session.typeContext) {
        override fun substituteType(type: ConeKotlinType): ConeKotlinType? =
            if (type is ConeErrorType || type.classId?.isLocal == true) session.builtinTypes.nullableAnyType.coneType
            else type.lowerBoundIfFlexible().takeIf { CompilerConeAttributes.RawType in it.attributes }?.withArguments(emptyArray())   // a type of Java code that leaves out its type arguments
    }

    /** With plain, type arguments have no wildcards; with false they have them wherever Kotlin's types allow it. */
    fun parameter(type: ConeKotlinType, plain: Boolean? = null) = map(type, fixed(plain) ?: mapper.typeContext.getOptimalModeForValueParameter(type))

    fun result(type: ConeKotlinType, plain: Boolean? = null) = map(type, fixed(plain) ?: mapper.typeContext.getOptimalModeForReturnType(type, false))

    private fun fixed(plain: Boolean?) = if (plain == null) null else WILDCARDS[plain]

    private companion object {
        /** The modes without and with wildcards. The function that makes them has other parameters in each version, of which the first one counts. */
        val WILDCARDS: Map<Boolean, TypeMappingMode?> = listOf(true, false).associateWith { plain ->
            val make = TypeMappingMode.Companion::class.java.methods.firstOrNull { it.name == "createWithConstantDeclarationSiteWildcardsMode" }
            // The third one keeps value classes, which it does only in type arguments: their mode is the last parameter.
            fun mode(inside: Boolean, arguments: Any?) = make?.invoke(TypeMappingMode.Companion, *make.parameterTypes.mapIndexed { i, t ->
                if (t == Boolean::class.javaPrimitiveType) i == 0 && plain || i == 2 && inside else arguments
            }.toTypedArray()) as TypeMappingMode?
            mode(false, mode(true, null))
        }
    }

    /** The type of a value of an annotation, where a KClass is a Class. */
    fun annotationValue(type: ConeKotlinType) = map(type, TypeMappingMode.VALUE_FOR_ANNOTATION)

    fun boxed(type: ConeKotlinType) = map(type, TypeMappingMode.GENERIC_ARGUMENT)

    /** A type argument without wildcards. */
    fun argument(type: ConeKotlinType) = WILDCARDS[true]?.let { map(type, it.toGenericArgumentMode(Variance.INVARIANT)) } ?: boxed(type)

    fun superType(type: ConeKotlinType) = map(type, TypeMappingMode.SUPER_TYPE)

    fun internalName(type: ConeKotlinType): String = Type.getType(map(type, TypeMappingMode.CLASS_DECLARATION).descriptor).internalName

    fun kind(type: ConeKotlinType): ClassKind? = regular(type)?.classKind

    fun regular(type: ConeKotlinType): FirRegularClassSymbol? =
        type.lowerBoundIfFlexible().fullyExpandedType(session).classId?.takeIf { !it.isLocal }?.let { session.symbolProvider.getClassLikeSymbolByClassId(it) } as? FirRegularClassSymbol

    /** Whether a function with the type as a parameter has a name that Java code cannot write. */
    fun mangles(type: ConeKotlinType): Boolean = manglesResult(type) && type.lowerBoundIfFlexible().fullyExpandedType(session).classId?.asFqNameString() != "kotlin.Result"

    /** The same for a member of a class with the type as its result. */
    fun manglesResult(type: ConeKotlinType): Boolean = regular(type)?.fir?.status?.let { it.isValue || it.isInline } == true

    fun typeParameters(ps: List<FirTypeParameterRef>): String {
        val own = ps.filterIsInstance<FirTypeParameter>()
        if (own.isEmpty()) return ""
        return own.joinToString("", "<", ">") { p ->
            val bounds = p.symbol.resolvedBounds.map { it.coneType }.filter { it !is ConeErrorType }
            val (interfaces, classes) = bounds.partition { kind(it) == ClassKind.INTERFACE || it is ConeTypeParameterType }
            val first = classes.firstOrNull()?.let { ":" + boxed(it).signature } ?: if (interfaces.isEmpty()) ":Ljava/lang/Object;" else ":"
            p.name.asString() + first + interfaces.joinToString("") { ":" + boxed(it).signature }
        }
    }
}
