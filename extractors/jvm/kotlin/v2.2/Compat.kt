package depviewer.kotlin

import org.jetbrains.kotlin.fir.declarations.FirSimpleFunction
import org.jetbrains.kotlin.compiler.plugin.CompilerPluginRegistrar

/** What Kotlin 2.2.0 to 2.3.10 name differently. */
typealias NamedFunction = FirSimpleFunction

@OptIn(org.jetbrains.kotlin.compiler.plugin.ExperimentalCompilerApi::class)
abstract class Registrar : CompilerPluginRegistrar() {
    val pluginId: String get() = PLUGIN
}
