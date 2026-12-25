package depviewer.kotlin

import org.jetbrains.kotlin.fir.declarations.FirSimpleFunction
import org.jetbrains.kotlin.compiler.plugin.CompilerPluginRegistrar

/** What Kotlin 2.2.0 to 2.3.10 name differently. */
typealias NamedFunction = FirSimpleFunction

/** Whether a method that the compiler writes under the name of Java's type repeats the exceptions of the Kotlin one. */
const val RENAMED_THROWS = false

@OptIn(org.jetbrains.kotlin.compiler.plugin.ExperimentalCompilerApi::class)
abstract class Registrar : CompilerPluginRegistrar() {
    val pluginId: String get() = PLUGIN
}
