/// Operators and shared declarations (FR-066).
class Vector {
  Vector operator +(Vector other) => this;
  Vector operator -() => this;
  int operator [](int i) => i;
  void operator []=(int i, int v) {}
  @override
  bool operator ==(Object other) => true;
  @override
  int get hashCode => 1;
}

class Plain {}

Vector plus(Vector a, Vector b) => a + b;
Vector minus(Vector a) => -a;
bool same(Vector a, Vector b) => a != b;
bool missing(Vector? a, Vector? b) => a == null || null != b;
int read(Vector a) => a[0];
int negated(Vector a) => -a[0];
int flipped(Vector a) => ~a[0];
int asserted(Vector a) => a[0]!;
void write(Vector a) {
  a[0] = 1;
}

void change(Vector a) {
  a[0] += 1;
}

void step(Vector a) {
  a[0]++;
}

Vector compound(Vector a, Vector b) {
  a += b;
  return a;
}

bool builtin(Plain a, Plain b, List<int> l) => a == b && l[0] + 1 > 2;

class Store {
  late Vector first, second;
  Vector third = Vector(), fourth = plus(Vector(), Vector());
}

Vector? topA, topB;
