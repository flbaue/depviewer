// Forms of one reference that must give the same dependency (FR-064).
export class Service {
  static run(): number { return 1; }
  static readonly size = 1;
  static nested = { deep: 1 };
}
export class Box<T> { value?: T; }
export interface Shape<T> { shape?: T; }
export class Payload { p = 1; }
export class Other { o = 1; }
export class Child extends Box<Payload> implements Shape<Box<Other>> { shape?: Box<Other>; }
export function work(): number { return 1; }

export function dot(): number { return Service.run(); }
export function bracket(): number { return Service["run"](); }
export function bracketRead(): number { return Service["size"]; }
export function destructured(): number { const { run } = Service; return run(); }
export function renamed(): number { const { run: go } = Service; return go(); }
export function destructuredRead(): number { const { size } = Service; return size; }
export function dynamic(key: "run"): number { return Service[key](); }
export function mutable(): number { let { run } = Service; run = work; return run(); }
export function wrapped(): number { return (work)(); }
export function wrappedTwice(): number { return ((Service.run))(); }
export function wrappedNew(): Payload { return new (Payload)(); }
export const held = (work);
