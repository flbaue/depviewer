# Part of scripts/check.sh, which sources it with the clone as working folder: the kinds of the
# dependencies in the head of a Java type. The helpers sets_* are in sets.sh.

# The kinds of the edges between two types, by simple name: kinds <model> <from> <to>.
java_kinds() {
python3 -I - "$1" "$2" "$3" <<'P'
import json, sys
d = json.load(open(sys.argv[1], encoding="utf-8"))
n = d["nodes"]
print(",".join(sorted(d["edgeKinds"][e[2]] for e in d["edges"] if n[e[0]]["n"] == sys.argv[2] and n[e[1]]["n"] == sys.argv[3])))
P
}

step_java() {
step "Java permits clauses and type arguments (spec/wiki/functional-requirements/FR-003-analyse-java-with-the-jdk-compiler.md)"
sets_tree java-types
sets_src main/java/p/All.java 'package p;
sealed interface Parent permits Child {}
final class Child implements Parent {}
sealed interface Inferred {}
final class Only implements Inferred {}
class Box<T> { static class In<U> {} }
interface Face<T> {}
class Payload {}
class Deep {}
class User extends Box<Payload> implements Face<Box<Deep>> {}
class Nested extends Box.In<Payload> {}'
sets_facts errors=0
while read -r from to want; do
  got=$(java_kinds "$L.json" "$from" "$to")
  [ "$got" = "${want#-}" ] || fail "java: $from > $to is '$got', expected '${want#-}'"
done <<'T'
Parent Child uses
Child Parent implements
Inferred Only -
User Box extends,uses
User Payload uses
User Face implements
User Deep uses
Nested In extends
Nested Payload uses
T
}
