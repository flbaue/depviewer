package k
import kotlin.annotation.AnnotationTarget.*
@Target(CLASS, FUNCTION, PROPERTY_GETTER, PROPERTY_SETTER, FIELD, VALUE_PARAMETER, CONSTRUCTOR, LOCAL_VARIABLE, ANNOTATION_CLASS, TYPE_PARAMETER, TYPE) annotation class A1
@Target(PROPERTY, FILE, TYPEALIAS, EXPRESSION) @Retention(AnnotationRetention.SOURCE) annotation class A2
@Retention(AnnotationRetention.BINARY) @MustBeDocumented annotation class A3(val a: Int = 1, val b: Array<String> = ["x"], vararg val c: Long, val e: En, val n: A1, val k: kotlin.reflect.KClass<out Number> = Int::class)
@Repeatable @Target(CLASS) @Retention(AnnotationRetention.SOURCE) annotation class A4(val v: String)
annotation class A5 { class Nested
    companion object { const val Z = 1 } }
