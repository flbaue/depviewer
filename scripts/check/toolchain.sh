# Part of scripts/check.sh, which sources it with the clone as working folder: the project's own
# toolchain, which every scan uses (FR-147). Each step is a function step_<name>; its body is not indented.

step_toolchain() {
step "the project's toolchain (spec/wiki/functional-requirements/FR-147-use-the-project-s-toolchain-on-every-scan.md)"
W="$(pwd -P)/$OUT/toolchain-step"; rm -rf "$W"; mkdir -p "$W"
toolchain_typescript
toolchain_processors
toolchain_unloadable
toolchain_lombok
toolchain_no_build
echo ok
}

# A TypeScript in the project folder whose main script writes a marker: it runs with no option.
toolchain_typescript() {
if [ -z "$HAVE_TS" ]; then skip "TypeScript case skipped: node not installed (set DEPVIEWER_NODE)"; return 0; fi
need_ts   # the pinned TypeScript, which the marker script loads
T="$W/ts"; cp -R test/fixture-ts "$T" && mkdir -p "$T/node_modules/typescript"
printf '{"name": "typescript", "version": "5.9.3", "main": "index.js"}\n' > "$T/node_modules/typescript/package.json"
printf 'require("fs").writeFileSync(%s, "ran\\n");\nmodule.exports = require(%s);\n' \
  "\"$T.marker\"" "\"$(pwd -P)/extractors/typescript/node_modules/typescript\"" > "$T/node_modules/typescript/index.js"
dv -o "$T.json" "$T" > "$T.log" 2>&1 || { cat "$T.log"; fail "scan with the project's TypeScript failed"; }
[ -e "$T.marker" ] || { cat "$T.log"; fail "the project's TypeScript did not run"; }
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not (len(a) == 1 and a[0]["source"] == "project" and "trusted" not in a[0]))' "$T.json" \
  || fail "the analysis does not record the project's TypeScript as source project, without trusted"
python3 -I test/checks/typescript.py "$T.json" > /dev/null
}

# processor <name>: a jar with the processor gen.Gen in the lib/ of $W/<name>, a copy of the fixture.
# GEN_MODE in the environment of the scan says what it does.
processor() {
  mkdir -p "$W/$1/lib" && cp -R test/fixture/. "$W/$1" && (cd "$W/gen/classes" && jar cf "$W/$1/lib/gen.jar" .)
}

# Annotation processors on the classpath run. What they write goes to a temporary folder. One that
# throws an exception, wherever it does, costs the scan only what processors add.
toolchain_processors() {
G="$W/gen"; mkdir -p "$G/src/gen" "$G/classes/META-INF/services" "$W/cwd"
cat > "$G/src/gen/Gen.java" <<'JAVA'
package gen;

import java.io.Writer;
import java.util.Set;
import javax.annotation.processing.*;
import javax.lang.model.SourceVersion;
import javax.lang.model.element.TypeElement;

@SupportedAnnotationTypes("*")
public class Gen extends AbstractProcessor {
    static final String MODE = String.valueOf(System.getenv("GEN_MODE"));
    boolean done;

    public Gen() {
        if (MODE.equals("constructor")) throw new IllegalStateException("gen broke in its constructor");
    }

    @Override
    public synchronized void init(ProcessingEnvironment env) {
        super.init(env);
        if (MODE.equals("init")) throw new IllegalStateException("gen broke in init");
    }

    @Override
    public SourceVersion getSupportedSourceVersion() { return SourceVersion.latestSupported(); }

    @Override
    public boolean process(Set<? extends TypeElement> annotations, RoundEnvironment env) {
        if (done) return false;
        done = true;
        if (MODE.equals("process")) throw new IllegalStateException("gen broke in process");
        if (MODE.equals("error")) throw new NoClassDefFoundError("gen/Missing");
        System.out.println("a processor may print");   // not into the extractor's fragment
        // A processor can also work on the analysed classes, and code it generated can end the analysis.
        if (MODE.equals("listener")) com.sun.source.util.JavacTask.instance(processingEnv).addTaskListener(new com.sun.source.util.TaskListener() {
            @Override
            public void finished(com.sun.source.util.TaskEvent e) {
                if (e.getKind() == com.sun.source.util.TaskEvent.Kind.ANALYZE) throw new IllegalStateException("gen broke in its listener");
            }
        });
        String body = MODE.equals("cast") ? "Object cast(com.example.app.From<String> f) { return (com.example.app.To<String>) f; }" : "";
        try (Writer w = processingEnv.getFiler().createSourceFile("gen.Generated").openWriter()) {
            w.write("package gen; public class Generated { " + body + " }");
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
        return false;
    }
}
JAVA
javac --release 17 -proc:none -d "$G/classes" "$G/src/gen/Gen.java" && echo gen.Gen > "$G/classes/META-INF/services/javax.annotation.processing.Processor"
processor proc
printf 'package com.example.app;\n\nclass UsesGen {\n    Object make() {\n        return new gen.Generated();\n    }\n}\n' > "$W/proc/src/main/java/com/example/app/UsesGen.java"
dvenv sh -c 'cd "$1" && shift && exec "$@"' sh "$W/cwd" "$DV_GO" -o "$W/proc.json" "$W/proc" > "$W/proc.log" 2>&1 || { cat "$W/proc.log"; fail "scan with a processor failed"; }
grep -q "a processor may print" "$W/proc.log" || { cat "$W/proc.log"; fail "the processor on the classpath did not run"; }
[ -z "$(find "$W/cwd" "$W/proc" -name Generated.java)" ] || fail "a processor wrote its source into the scan's folders"
# The class the processor wrote is neither a node nor an external, and the reference to it is left out.
python3 -I -c 'import json,sys; n=json.load(open(sys.argv[1]))["nodes"]; bad=[x.get("q") for x in n if "Generated" in x.get("q", "")]; sys.exit(str(bad) if bad else 0)' "$W/proc.json" \
  || fail "a class a processor generated is in the model"
[ -z "$(find "${TMPDIR:-/tmp}" -maxdepth 1 -name 'depviewer-javac*' 2>/dev/null)" ] || fail "javac's temporary folder is left"
# When javac itself breaks off after the processors have run (see causes_broken_off), no processor is to blame: what
# they generated stays, so that only To.java and Broken.java have an error more than before.
B="$W/proc-broken"; cp -R "$W/proc" "$B"
printf 'package com.example.app;\n\ninterface To<T> extends gone.lib.Gone<T> { }\n' > "$B/src/main/java/com/example/app/To.java"
printf 'package com.example.app;\n\ninterface From<T> { }\n' > "$B/src/main/java/com/example/app/From.java"
printf 'package com.example.app;\n\nclass Broken {\n    To<String> cast(From<String> f) { return (To<String>) f; }\n}\n' > "$B/src/main/java/com/example/app/Broken.java"
dv -o "$B.json" "$B" > "$B.log" 2>&1 || { cat "$B.log"; fail "a scan in which javac breaks off after a processor fails"; }
grep -q "^java: javac broke off in .*/Broken\.java: " "$B.log" || { cat "$B.log"; fail "javac does not break off, so this case tests nothing"; }
! grep "annotation processor crashed" "$B.log" || fail "a processor is blamed for an exception of javac"
errors() { sed -n 's/^java: \([0-9]*\) compile errors.*/\1/p' "$1"; }
[ "$(errors "$B.log")" = "$(($(errors "$W/proc.log") + 2))" ] || { cat "$B.log"; fail "what a processor generated is lost when javac breaks off"; }
# Javac breaks off in the generated class: the run is repeated without it, and that counts as an error.
rm "$B/src/main/java/com/example/app/Broken.java"; for f in To From; do sed 's/^interface/public interface/' "$B/src/main/java/com/example/app/$f.java" > "$W/$f" && mv "$W/$f" "$B/src/main/java/com/example/app/$f.java"; done
GEN_MODE=cast dv -o "$B.json" "$B" > "$B.log" 2>&1 || { cat "$B.log"; fail "a scan in which javac breaks off in generated code fails"; }
grep -q "^java: an annotation processor crashed" "$B.log" || { cat "$B.log"; fail "javac breaking off in generated code is not counted"; }
# The crash: the model is that of the same project without a processor in its jar, with one more error.
processor crash
need_model
# Two modules that declare one class are read in several javac runs (FR-099): each goes on alone.
M="$W/crash-maven"; cp -R test/fixture-maven "$M" && mkdir -p "$M/app/lib" && cp "$W/crash/lib/gen.jar" "$M/app/lib/"
dv -o "$M-none.json" test/fixture-maven > "$M-none.log" 2>&1 || { cat "$M-none.log"; fail "scan of the Maven fixture failed"; }
for mode in process error init constructor listener; do
  GEN_MODE=$mode dv -o "$W/crash.json" "$W/crash" > "$W/crash.log" 2>&1 || { cat "$W/crash.log"; fail "a processor that crashes ($mode) fails the scan"; }
  grep -q "^java: an annotation processor crashed, so its javac run is repeated without processors: .*gen" "$W/crash.log" \
    || { cat "$W/crash.log"; fail "the crash of a processor ($mode) is not named"; }
  grep -q "^note: .*: processor-crashed: " "$W/crash.log" || { cat "$W/crash.log"; fail "a crash ($mode) is not named as the cause (FR-148)"; }
  python3 -I test/checks/crashed.py "$OUT/fixture.json" "$W/crash.json" one || { cat "$W/crash.log"; fail "a crash ($mode) changes the model"; }
  GEN_MODE=$mode dv -o "$M.json" "$M" > "$M.log" 2>&1 || { cat "$M.log"; fail "a crash ($mode) in several javac runs fails the scan"; }
  python3 -I test/checks/crashed.py "$M-none.json" "$M.json" some || { cat "$M.log"; fail "a crash ($mode) in several javac runs changes the model"; }
done
}

# javac loads the processor classes before it reads the sources: a class that does not load costs no more
# than a crash later. A jar without the superclass of its processor, and one for a newer Java.
toolchain_unloadable() {
U="$W/unloadable"; mkdir -p "$U/src/gen" "$U/classes/META-INF/services"
printf 'package gen;\n\npublic abstract class Base extends javax.annotation.processing.AbstractProcessor { }\n' > "$U/src/gen/Base.java"
printf 'package gen;\n\npublic class Late extends Base {\n    public boolean process(java.util.Set<? extends javax.lang.model.element.TypeElement> a, javax.annotation.processing.RoundEnvironment e) { return false; }\n}\n' > "$U/src/gen/Late.java"
javac --release 17 -proc:none -d "$U/classes" "$U"/src/gen/*.java && echo gen.Late > "$U/classes/META-INF/services/javax.annotation.processing.Processor"
for case in superclass newer; do
  N="$W/$case"; mkdir -p "$N/lib" && cp -R "$U/classes" "$N.classes" && cp -R test/fixture/. "$N"
  if [ $case = superclass ]; then rm "$N.classes/gen/Base.class"
  else python3 -I -c 'import sys; f = open(sys.argv[1], "r+b"); f.seek(6); f.write(bytes([1, 0]))' "$N.classes/gen/Late.class"; fi
  (cd "$N.classes" && jar cf "$N/lib/late.jar" .)
  dv -o "$N.json" "$N" > "$N.log" 2>&1 || { cat "$N.log"; fail "a processor that does not load ($case) fails the scan"; }
  grep -q "^java: an annotation processor crashed, so its javac run is repeated without processors: .*gen[./]" "$N.log" \
    || { cat "$N.log"; fail "a processor that does not load ($case) is not named"; }
  python3 -I test/checks/crashed.py "$OUT/fixture.json" "$N.json" one || { cat "$N.log"; fail "a processor that does not load ($case) changes the model"; }
  cp -R test/fixture-maven "$N-maven" && mkdir -p "$N-maven/app/lib" && cp "$N/lib/late.jar" "$N-maven/app/lib/"
  dv -o "$N-maven.json" "$N-maven" > "$N-maven.log" 2>&1 || { cat "$N-maven.log"; fail "a processor that does not load ($case) fails several javac runs"; }
  python3 -I test/checks/crashed.py "$W/crash-maven-none.json" "$N-maven.json" some || { cat "$N-maven.log"; fail "a processor that does not load ($case) changes the model of several javac runs"; }
done
# javac also breaks off on a jar it cannot read, with and without processors: no processor is to blame.
N="$W/badjar"; mkdir -p "$N/lib" && cp -R test/fixture/. "$N" && echo "not a jar" > "$N/lib/bad.jar"
dv -o "$N.json" "$N" > "$N.log" 2>&1 || { cat "$N.log"; fail "a jar javac cannot read fails the scan"; }
grep -q "^java: warning: analysis stopped early" "$N.log" || { cat "$N.log"; fail "the unreadable jar does not stop javac, so this case tests nothing"; }
if grep -q "annotation processor" "$N.log"; then cat "$N.log"; fail "a processor is blamed for a jar javac cannot read"; fi
}

# A getter Lombok generates: javac runs Lombok from the classpath (lib/), and a call of the getter
# links to its class. The getter is not in the model.
toolchain_lombok() {
need_lombok
[ -n "$LOMBOK" ] || return 0
L="$W/lombok"; cp -R test/fixture "$L" && mkdir -p "$L/lib" && cp "$LOMBOK" "$L/lib/"
mkdir -p "$L/src/main/java/com/example/customer"
printf 'package com.example.customer;\n\n@lombok.Getter\n@lombok.Builder(toBuilder = true, builderMethodName = "builder")\npublic class Customer {\n    private final String name;\n}\n' > "$L/src/main/java/com/example/customer/Customer.java"
printf 'package com.example.customer;\n\npublic class Greeting {\n    String text(Customer customer) {\n        return "hello " + customer.getName();\n    }\n\n    Customer make() {\n        return Customer.builder().name("bo").build();\n    }\n}\n' > "$L/src/main/java/com/example/customer/Greeting.java"
# Real declarations the test for generated ones must keep: a compact record constructor and a class
# with a comment before its name.
printf 'package com.example.customer;\n\npublic record Money(long cents) {\n    public Money {\n        if (cents < 0) throw new IllegalArgumentException(Tax.rate());\n    }\n}\n\nclass /* note */ Tax {\n    static String rate() { return "0"; }\n}\n' > "$L/src/main/java/com/example/customer/Money.java"
dv -o "$L.json" "$L" > "$L.log" 2>&1 || { cat "$L.log"; fail "Lombok scan failed"; }
python3 -I - "$L.json" <<'PY' || { cat "$L.log"; fail "Lombok case: see above"; }
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]; k = d["edgeKinds"]
q = {i: x.get("q", "") for i, x in enumerate(n)}
text = [i for i in q if q[i] == "com.example.customer.Greeting.text(Customer)"]
assert len(text) == 1, "no Greeting.text(Customer)"
calls = {q[t] for f, t, kind, c, l in d["edges"] if f == text[0] and k[kind] == "call"}
generated = [x["q"] for x in n if x.get("k") in ("method", "field", "class", "ctor") and any(g in x.get("q", "") for g in ("getName", "uilder"))]
assert not generated, f"generated members are in the model: {generated}"
assert not [x for x in n if x.get("k") == "ext-type" and x.get("q", "").startswith("com.example.customer")], "a project class is also an external"
money = [i for i in q if q[i] == "com.example.customer.Money.Money(long)"]
assert money and "com.example.customer.Tax.rate()" in {q[t] for f, t, kind, c, l in d["edges"] if f == money[0]}, "the compact constructor or the class Tax is missing"
assert calls == {"com.example.customer.Customer"}, f"the call links to {calls}"
make = [i for i in q if q[i] == "com.example.customer.Greeting.make()"]
made = {q[t] for f, t, kind, c, l in d["edges"] if f == make[0]}
assert made <= {"com.example.customer.Customer"} and made, f"Customer.builder()... links to {made}"
PY
}

# A scan starts no build tool in the project (CON-015): fakes on the PATH, and as the wrappers of
# the project, note the folder they are started in.
toolchain_no_build() {
B="$W/builds"; mkdir -p "$B/bin" "$B/maven" "$B/gradle/src/main/java/g" "$B/npm"
for t in mvn mvnw gradle gradlew npm npx yarn pnpm; do
  printf '#!/bin/sh\necho "%s in $(pwd -P)" >> "%s"\nexit 1\n' "$t" "$B/started" > "$B/bin/$t" && chmod +x "$B/bin/$t"
done
cp -R test/fixture-maven/. "$B/maven"; cp "$B/bin/mvnw" "$B/maven/"
printf 'plugins { id("java") }\n' > "$B/gradle/build.gradle.kts"; cp "$B/bin/gradlew" "$B/gradle/"
printf 'package g;\n\nclass G { }\n' > "$B/gradle/src/main/java/g/G.java"
cp -R test/fixture-ts/. "$B/npm"
need_ts   # the pinned TypeScript is there, so that depviewer installs none of its own dependencies here
for p in maven gradle ${HAVE_TS:+npm}; do
  PATH="$B/bin:$PATH" dv -o "$B/$p.json" "$B/$p" > "$B/$p.log" 2>&1 || { cat "$B/$p.log"; fail "scan of the $p project failed"; }
  python3 -I -c 'import json,sys; sys.exit(not any(n["k"] == "file" for n in json.load(open(sys.argv[1]))["nodes"]))' "$B/$p.json" || fail "the $p project gives no files"
done
[ ! -e "$B/started" ] || { cat "$B/started"; fail "a scan started a build tool"; }
}
