@file:OptIn(org.jetbrains.kotlin.compiler.plugin.ExperimentalCompilerApi::class)

package depviewer.kotlin

import org.jetbrains.kotlin.cli.common.arguments.K2JVMCompilerArguments
import org.jetbrains.kotlin.cli.common.arguments.parseCommandLineArguments
import org.jetbrains.kotlin.cli.common.messages.CompilerMessageSeverity
import org.jetbrains.kotlin.cli.common.messages.CompilerMessageSourceLocation
import org.jetbrains.kotlin.cli.common.messages.MessageCollector
import org.jetbrains.kotlin.cli.jvm.K2JVMCompiler
import org.jetbrains.kotlin.config.CompilerConfiguration
import org.jetbrains.kotlin.config.Services
import org.jetbrains.kotlin.diagnostics.DiagnosticReporter
import org.jetbrains.kotlin.fir.FirSession
import org.jetbrains.kotlin.fir.analysis.checkers.MppCheckerKind
import org.jetbrains.kotlin.fir.analysis.checkers.context.CheckerContext
import org.jetbrains.kotlin.fir.analysis.checkers.declaration.DeclarationCheckers
import org.jetbrains.kotlin.fir.analysis.checkers.declaration.FirFileChecker
import org.jetbrains.kotlin.fir.analysis.extensions.FirAdditionalCheckersExtension
import org.jetbrains.kotlin.fir.declarations.FirFile
import org.jetbrains.kotlin.fir.extensions.FirExtensionRegistrar
import org.jetbrains.kotlin.fir.extensions.FirExtensionRegistrarAdapter
import java.util.function.BiConsumer
import java.util.function.Consumer
import java.util.function.Function

const val PLUGIN = "depviewer"

/**
 * The part of the jvm extractor that runs inside the Kotlin compiler (spec FR-052). KotlinCompiler loads it with
 * the compiler's jars and calls [run], which starts the compiler with this plugin. For each file the plugin
 * reports its declarations, what they refer to and the class files javac needs to see them. The compiler
 * stops after its analysis and writes nothing.
 */
object Run {
    private val version = org.jetbrains.kotlin.config.KotlinCompilerVersion.VERSION.split('.', '-').take(2).map { it.toIntOrNull() ?: 0 }

    /** Whether the project's Kotlin is at least this one. */
    fun since(major: Int, minor: Int) = version[0] > major || version[0] == major && version[1] >= minor

    /** Takes the rows KotlinModel reads: declarations, references and names for Java. */
    lateinit var rows: Consumer<Array<String>>
    /** Takes "file\nclass name" and the bytes of a class for javac. */
    lateinit var classes: BiConsumer<String, ByteArray>
    /** The name a build gives the module of a file: it is part of the JVM name of an internal member. */
    lateinit var module: Function<String, String>
    /** The simple names of the types that Java classes extend. */
    lateinit var extended: Set<String>
    /** Set once the analysis is done with a file. No code is wanted, and an error keeps the compiler from generating it. */
    @Volatile var analysed = false
    /** What this plugin's build does not find in the compiler: it does not fit this version. */
    @Volatile var unfit: LinkageError? = null
    private lateinit var errors: Consumer<Array<String>>

    /** Runs the compiler. The lists are the plugin, the Java sources, the names, uses and files of the fragments, and the names of the types that Java classes extend. Errors go to [errors] as {file or "", line, message}. Returns why the compiler cannot be used, or "". */
    @JvmStatic
    fun run(args: Array<String>, lists: List<List<String>>, rows: Consumer<Array<String>>, classes: BiConsumer<String, ByteArray>,
            errors: Consumer<Array<String>>, module: Function<String, String>): String {
        this.rows = rows
        this.classes = classes
        this.module = module
        this.errors = errors
        extended = lists[5].toSet()
        analysed = false
        unfit = null
        val facades = Facades()
        FileCheck.facades = facades
        val arguments = K2JVMCompilerArguments()
        parseCommandLineArguments(args.asList(), arguments)
        val (plugin, java, names, refines, sources) = lists.map { it.toTypedArray() }
        arguments.pluginClasspaths = plugin
        arguments.javaSourceRoots = java
        if (names.isNotEmpty()) {
            arguments.fragments = names
            arguments.fragmentRefines = refines
            arguments.fragmentSources = sources
        }
        val collector = object : MessageCollector {
            override fun clear() {}
            override fun hasErrors() = analysed
            override fun report(severity: CompilerMessageSeverity, message: String, location: CompilerMessageSourceLocation?) {
                if (severity.isError) errors.accept(arrayOf(location?.path ?: "", (location?.line ?: 0).toString(), message))
            }
        }
        K2JVMCompiler().exec(collector, Services.EMPTY, arguments)
        facades.write()
        return unfit?.toString() ?: ""
    }

    /** Runs a part of the analysis of a file. When it fails, the file misses something, but the compiler goes on. */
    fun part(path: String, analyse: () -> Unit) {
        try {
            analyse()
        } catch (e: LinkageError) {
            unfit = e
        } catch (e: RuntimeException) {
            errors.accept(arrayOf(path, "0", "[DEPVIEWER] not read completely: $e at ${e.stackTrace.firstOrNull { it.className.startsWith("depviewer.") }}"))
        }
    }
}

class DepviewerRegistrar : Registrar() {
    override val supportsK2 = true

    override fun ExtensionStorage.registerExtensions(configuration: CompilerConfiguration) {
        FirExtensionRegistrarAdapter.registerExtension(object : FirExtensionRegistrar() {
            override fun ExtensionRegistrarContext.configurePlugin() { +::Checkers }
        })
    }
}

class Checkers(session: FirSession) : FirAdditionalCheckersExtension(session) {
    override val declarationCheckers = object : DeclarationCheckers() {
        override val fileCheckers: Set<FirFileChecker> = setOf(FileCheck)
    }
}

/** Called with each file once its bodies are resolved. */
object FileCheck : FirFileChecker(MppCheckerKind.Common) {
    lateinit var facades: Facades

    context(context: CheckerContext, reporter: DiagnosticReporter)
    override fun check(declaration: FirFile) {
        Run.analysed = true
        val source = Source(declaration)
        Run.part(source.path) { Declarations(source).file() }
        Run.part(source.path) { References(source).file() }
        Run.part(source.path) { Stubs(source, facades, context.scopeSession).file() }
    }
}
