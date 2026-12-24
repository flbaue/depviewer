package depviewer.kotlin

import org.jetbrains.kotlin.fir.declarations.FirNamedFunction
import org.jetbrains.kotlin.compiler.plugin.CompilerPluginRegistrar

/** What Kotlin 2.4.0 to 2.5.0 name differently. */
typealias NamedFunction = FirNamedFunction

@OptIn(org.jetbrains.kotlin.compiler.plugin.ExperimentalCompilerApi::class)
abstract class Registrar : CompilerPluginRegistrar() {
    override val pluginId: String get() = PLUGIN
}
