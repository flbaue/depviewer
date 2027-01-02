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

// Each shorthand with its written-out form.
Shade shortConst() => const .zero();
Shade longConst() => const Shade.zero();
const Shade shortInConst = .zero();
const Shade longInConst = Shade.zero();
Shade shortNamed() => .named(1);
Shade longNamed() => Shade.named(1);
Shade shortNew() => .new(3);
Shade longNew() => Shade(3);
Plainest shortDefault() => .new();
Plainest longDefault() => Plainest();
Tone<Shade> shortGeneric() => .of(.zero());
Tone<Shade> longGeneric() => Tone.of(Shade.zero());
Shade shortCall() => .parse('a');
Shade longCall() => Shade.parse('a');
Shade shortRead() => .dark;
Shade longRead() => Shade.dark;
Shade shortMaker() => .maker();
Shade longMaker() => Shade.maker();
int shortExternal() => .parse('1');
int longExternal() => int.parse('1');
