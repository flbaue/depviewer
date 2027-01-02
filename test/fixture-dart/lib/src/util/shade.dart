/// Dot shorthands name a member of the type the context expects (FR-066).
class Shade {
  const Shade(this.level);
  const Shade.zero() : level = 0;
  factory Shade.named(int level) => Shade(level);
  final int level;
  static const Shade dark = Shade.zero();
  static Shade parse(String s) => Shade(s.length);
  static Shade Function() maker = Shade.zero;
}

class Plainest {}

class Tone<T> {
  Tone.of(T value);
}

Shade shortConst() => const .zero();
const Shade inConst = .zero();
Shade shortNamed() => .named(1);
Shade shortNew() => .new(3);
Plainest shortDefault() => .new();
Tone<Shade> shortGeneric() => .of(.zero());
Shade shortCall() => .parse('a');
Shade shortRead() => .dark;
Shade shortMaker() => .maker();
int shortExternal() => .parse('1');
