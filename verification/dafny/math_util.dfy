// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 8 Dafny model for pluto/math_util (math_util/integer.go and the
// Modulo and GCD of number.go).  Go's integer types are kinds — a width and
// a signedness — so that one proof covers int8, int16, int32, int64, int,
// uint8, uint16, uint32, uint64, uint and uintptr alike.  A value of a kind
// is a mathematical integer in the kind's range, and what Go's conversion
// T(x) makes of an out-of-range integer is the kind's wraparound.
//
// Proves:
//   - CheckedAdd, CheckedSubtract, CheckedMultiply and CheckedConvert
//     return the mathematical result and true exactly when it is a value
//     of the kind, and zero and false otherwise.  That includes Go's own
//     overflow tests: the bound comparisons for addition and subtraction,
//     the division of the wrapped product for multiplication (signed and
//     unsigned), and the range comparisons for a conversion between every
//     pair of kinds.
//   - SaturatingAdd, SaturatingSubtract, SaturatingMultiply and
//     SaturatingConvert return the mathematical result, or the nearest
//     bound of the kind when the result lies outside it.
//   - Modulo returns the Euclidean remainder — at least 0 and below the
//     divisor, the dividend less a multiple of it — and reports a zero
//     divisor, and a negative divisor of a signed kind, as its two errors.
//   - GCD returns the greatest common divisor of |a| and |b| (a common
//     divisor that is at least every common divisor) whenever that is a
//     value of the kind, and reports overflow exactly when it is not: for
//     a signed kind whose gcd is 2^(bits-1).
//   - Go's own / and % on values of a kind are the quotient and remainder
//     truncated toward zero, except Min / -1, which wraps to Min with
//     remainder 0 — the case Go's checked multiplication sets aside.
//
// Not modelled: IsPowerOfTwo and Mean (bitwise operators and a shift on
// native integers, which the verifier has no laws this phase could use);
// CheckedPow, SaturatingPow, Factorial and Binomial; the rounding modes of
// Divide, Log2, Log10 and Sqrt; IsPrime with its Montgomery arithmetic; and
// the panics and errors that need no proof (a negative exponent, a
// negative factorial argument).  CheckedPow is built from CheckedMultiply
// and SaturatingPow from CheckedPow, so what is proved here is their next
// step, not the loops around it.
//
// Solving note (as crc.dfy): 2^bits is {:opaque} with its doubling law in a
// lemma — visible as a body or as a postcondition, it unfolds without end —
// and every division and remainder by a symbolic divisor goes through
// ModUnique, the uniqueness of Euclidean division.

module MathUtilModel {
  // -------------------------------------------------------------------------
  // 0. Arithmetic facts
  // -------------------------------------------------------------------------

  function Abs(x: int): int {
    if x >= 0 then x else -x
  }

  // Euclidean division by a positive divisor is unique.  This is the handle
  // on every / and % with a divisor the solver cannot see.
  lemma {:induction false} ModUnique(x: int, y: int, q: int, r: int)
    requires y > 0
    requires x == y * q + r
    requires 0 <= r < y
    ensures x % y == r
    ensures x / y == q
  {
    var dq := x / y - q;
    var dr := x % y - r;
    assert x == y * (x / y) + x % y;
    assert y * dq + dr == 0;
    if dq >= 1 {
      assert y * dq >= y;
      assert 0 - dr >= y;
      assert dr < y;
      assert false;
    } else if dq <= -1 {
      assert y * dq <= -y;
      assert 0 - dr <= -y;
      assert dr > -y;
      assert false;
    }
  }

  lemma {:induction false} ModAddMultiple(a: int, q: int, s: int)
    requires s > 0
    requires 0 <= a < s
    ensures (a + q * s) % s == a
    ensures (a + q * s) / s == q
  {
    ModUnique(a + q * s, s, q, a);
  }

  lemma {:induction false} DivExact(t: int, s: int)
    requires s > 0
    ensures s * t / s == t
    ensures s * t % s == 0
  {
    ModUnique(s * t, s, t, 0);
  }

  // A nonzero factor makes a product at least as far from zero as the other one.
  lemma {:induction false} ProductBound(d: int, y: int)
    requires d != 0 && y != 0
    ensures d * y >= Abs(y) || d * y <= -Abs(y)
  {
    if d >= 1 && y >= 1 {
      assert d * y >= y;
    } else if d >= 1 && y <= -1 {
      assert d * y <= y;
    } else if d <= -1 && y >= 1 {
      assert d * y <= -y;
    } else {
      assert d * y >= -y;
    }
  }

  // Division by a positive divisor does not increase a nonnegative number.
  lemma {:induction false} DivShrinks(x: int, y: int)
    requires y >= 1
    requires x >= 0
    ensures 0 <= x / y <= x
    ensures 0 <= x % y <= x
  {
    var q := x / y;
    var r := x % y;
    assert x == q * y + r;
    assert 0 <= r < y;
    if q > x {
      assert q >= 1;
      assert q * y >= q;
      assert false;
    }
  }

  // Multiplying by a positive number keeps the order.
  lemma {:induction false} MulMono(c: int, a: int, b: int)
    requires c <= a && 1 <= b
    ensures c * b <= a * b
  {
    if c != a {
      assert a - c >= 1;
      assert (a - c) * b >= b;
      assert a * b == c * b + (a - c) * b;
    }
  }

  // -------------------------------------------------------------------------
  // 1. Integer kinds: bounds and wraparound
  // -------------------------------------------------------------------------

  datatype Sign = Signed | Unsigned

  // An integer type by width and signedness: Go's int8, int16, int32, int64
  // and int, and its uint8, uint16, uint32, uint64, uint and uintptr.  A value
  // of a kind is a mathematical integer in [Min, Max].
  datatype Kind = Kind(sign: Sign, bits: nat) {
    // Two's complement needs a sign bit and a digit bit.
    predicate Valid() {
      bits >= 2
    }
  }

  const Int8: Kind := Kind(Signed, 8)
  const Int16: Kind := Kind(Signed, 16)
  const Int32: Kind := Kind(Signed, 32)
  const Int64: Kind := Kind(Signed, 64)
  const Uint8: Kind := Kind(Unsigned, 8)
  const Uint16: Kind := Kind(Unsigned, 16)
  const Uint32: Kind := Kind(Unsigned, 32)
  const Uint64: Kind := Kind(Unsigned, 64)

  // 2 to the w.  It is opaque, and its laws are lemmas: the recursion
  // 2 * Pow2(w - 1), visible as a body or as a postcondition, unfolds
  // without end under a symbolic w.
  function {:opaque} Pow2(w: nat): nat
    ensures Pow2(w) >= 1
    ensures w >= 1 ==> Pow2(w) >= 2
  {
    if w == 0 then 1 else 2 * Pow2(w - 1)
  }

  lemma {:induction false} Pow2Zero()
    ensures Pow2(0) == 1
  {
    assert Pow2(0) == 1 by {
      reveal Pow2();
    }
  }

  lemma {:induction false} Pow2Double(w: nat)
    requires w >= 1
    ensures Pow2(w) == 2 * Pow2(w - 1)
  {
    assert Pow2(w) == 2 * Pow2(w - 1) by {
      reveal Pow2();
    }
  }

  lemma {:induction false} Pow2Mono(a: nat, b: nat)
    requires a <= b
    ensures Pow2(a) <= Pow2(b)
    decreases b - a
  {
    if a < b {
      Pow2Double(b);
      Pow2Mono(a, b - 1);
    }
  }

  // 2^(bits-1): the magnitude of the smallest signed value.
  function {:induction false} Half(k: Kind): nat
    requires k.Valid()
    ensures Half(k) >= 2
  {
    Pow2(k.bits - 1)
  }

  // The number of values of a kind.
  function {:induction false} Size(k: Kind): nat
    requires k.Valid()
    ensures Size(k) == 2 * Half(k)
    ensures Size(k) >= 4
  {
    2 * Half(k)
  }

  // The smallest value of a kind: -2^(bits-1) when signed (Go's signedBounds
  // is -maximum - 1 with maximum 2^(bits-1)-1), 0 when unsigned.
  function {:induction false} Min(k: Kind): int
    requires k.Valid()
  {
    if k.sign == Signed then 0 - Half(k) else 0
  }

  // The largest value of a kind: 2^(bits-1)-1 when signed, 2^bits-1 when
  // unsigned (Go's signedBounds and unsignedMax).
  function {:induction false} Max(k: Kind): int
    requires k.Valid()
  {
    Min(k) + Size(k) - 1
  }

  // x is a value of the kind.
  predicate {:induction false} In(k: Kind, x: int)
    requires k.Valid()
  {
    Min(k) <= x <= Max(k)
  }

  // The value of the kind that T(x) yields in Go for the integer x: the one
  // congruent to x modulo the size of the kind.
  function {:induction false} Wrap(k: Kind, x: int): int
    requires k.Valid()
  {
    Min(k) + (x - Min(k)) % Size(k)
  }

  // The nearest value of the kind, below or above.
  function {:induction false} Clamp(k: Kind, x: int): int
    requires k.Valid()
  {
    if x < Min(k) then Min(k) else if x > Max(k) then Max(k) else x
  }

  lemma {:induction false} KindBounds(k: Kind)
    requires k.Valid()
    ensures Size(k) == Pow2(k.bits)
    ensures k.sign == Signed ==> Min(k) + Half(k) == 0 && Max(k) + 1 == Half(k)
    ensures k.sign == Unsigned ==> Min(k) == 0 && Max(k) + 1 == Size(k)
    ensures Min(k) <= 0 < Max(k)
    ensures forall x :: In(k, x) <==> 0 <= x - Min(k) < Size(k)
  {
    Pow2Double(k.bits);
  }

  lemma {:induction false} WrapIn(k: Kind, x: int)
    requires k.Valid()
    ensures In(k, Wrap(k, x))
  {
    KindBounds(k);
  }

  // Wrapping is the identity on the kind's own values, and only on them.
  lemma {:induction false} WrapIsIn(k: Kind, x: int)
    requires k.Valid()
    ensures (Wrap(k, x) == x) <==> In(k, x)
  {
    KindBounds(k);
    WrapIn(k, x);
  }

  // The one value of the kind congruent to x modulo its size.
  lemma {:induction false} WrapCongruent(k: Kind, x: int, y: int)
    requires k.Valid()
    requires In(k, y)
    requires (x - y) % Size(k) == 0
    ensures Wrap(k, x) == y
  {
    var s := Size(k);
    var q := (x - y) / s;
    assert x - y == q * s;
    ModAddMultiple(y - Min(k), q, s);
    WrapIsIn(k, y);
  }

  // A value written as its wrapped value plus a multiple of the size, the
  // multiple being the signed distance from Min in sizes.
  lemma {:induction false} WrapSplit(k: Kind, x: int)
    requires k.Valid()
    ensures var q := (x - Min(k)) / Size(k); x == Wrap(k, x) + q * Size(k)
    ensures In(k, x) <==> (x - Min(k)) / Size(k) == 0
  {
    var s := Size(k);
    var t := x - Min(k);
    assert t == s * (t / s) + t % s;
    assert Wrap(k, x) == Min(k) + t % s;
    KindBounds(k);
  }

  // Every value of a signed kind has magnitude at most Half.
  lemma {:induction false} SignedMagnitude(k: Kind, x: int)
    requires k.Valid()
    requires In(k, x)
    ensures k.sign == Signed ==> Abs(x) <= Half(k)
  {
    KindBounds(k);
  }

  // -------------------------------------------------------------------------
  // 2. Division as Go does it
  // -------------------------------------------------------------------------

  // Go's x / y on mathematical integers: truncated toward zero.
  function TDiv(x: int, y: int): int
    requires y != 0
  {
    if (x < 0) == (y < 0) then Abs(x) / Abs(y) else -(Abs(x) / Abs(y))
  }

  // Go's x % y: the remainder, with the sign of x.
  function TMod(x: int, y: int): int
    requires y != 0
  {
    if x >= 0 then Abs(x) % Abs(y) else -(Abs(x) % Abs(y))
  }

  lemma {:induction false} TruncDivMod(x: int, y: int)
    requires y != 0
    ensures x == TDiv(x, y) * y + TMod(x, y)
    ensures x >= 0 ==> 0 <= TMod(x, y) < Abs(y)
    ensures x < 0 ==> -Abs(y) < TMod(x, y) <= 0
  {
    var q := Abs(x) / Abs(y);
    var r := Abs(x) % Abs(y);
    assert Abs(x) == q * Abs(y) + r && 0 <= r < Abs(y);
    if x >= 0 {
      assert Abs(x) == x;
    } else {
      assert Abs(x) == -x;
    }
    if y > 0 {
      assert Abs(y) == y;
    } else {
      assert Abs(y) == -y;
    }
    if (x < 0) == (y < 0) {
      assert TDiv(x, y) == q;
    } else {
      assert TDiv(x, y) == -q;
    }
  }

  // The truncated quotient is the one q with x == q * y + s and s smaller than
  // |y| on the side of x's sign.
  lemma {:induction false} TruncIs(x: int, y: int, q: int, s: int)
    requires y != 0
    requires x == q * y + s
    requires x >= 0 ==> 0 <= s < Abs(y)
    requires x < 0 ==> -Abs(y) < s <= 0
    ensures TDiv(x, y) == q
    ensures TMod(x, y) == s
  {
    TruncDivMod(x, y);
    var d := TDiv(x, y) - q;
    var e := TMod(x, y) - s;
    assert d * y + e == 0;
    assert Abs(e) < Abs(y);
    if d != 0 {
      ProductBound(d, y);
      assert Abs(d * y) >= Abs(y);
      assert d * y == -e;
      assert false;
    }
  }

  // Go's x / y for values of a kind: Euclidean division of nonnegative values
  // when unsigned; when signed, the quotient truncated toward zero, which is
  // Min for Min / -1 because it wraps.
  function {:induction false} GoDiv(k: Kind, x: int, y: int): int
    requires k.Valid() && In(k, x) && In(k, y) && y != 0
  {
    if k.sign == Unsigned then x / y else Wrap(k, TDiv(x, y))
  }

  // Go's x % y for values of a kind: x - (x / y) * y.
  function {:induction false} GoMod(k: Kind, x: int, y: int): int
    requires k.Valid() && In(k, x) && In(k, y) && y != 0
    ensures In(k, GoMod(k, x, y))
  {
    Wrap(k, x - GoDiv(k, x, y) * y)
  }

  // Go's quotient is a value of the kind.
  lemma {:induction false} GoDivIn(k: Kind, x: int, y: int)
    requires k.Valid() && In(k, x) && In(k, y) && y != 0
    ensures In(k, GoDiv(k, x, y))
  {
    if k.sign == Unsigned {
      DivShrinks(x, y);
      KindBounds(k);
    } else {
      WrapIn(k, TDiv(x, y));
    }
  }

  // The truncated quotient of a signed kind's values is a value of the kind,
  // and the remainder always is, except for the one quotient that overflows.
  lemma {:induction false} TruncInKind(k: Kind, x: int, y: int)
    requires k.Valid() && k.sign == Signed
    requires In(k, x) && In(k, y) && y != 0
    ensures In(k, TMod(x, y))
    ensures x != Min(k) || y != -1 ==> In(k, TDiv(x, y))
  {
    var h: int := Half(k);
    KindBounds(k);
    SignedMagnitude(k, x);
    SignedMagnitude(k, y);
    assert Min(k) == 0 - h && Max(k) == h - 1;
    assert h >= 2;
    TruncDivMod(x, y);
    assert -Abs(y) < TMod(x, y) < Abs(y);
    assert Abs(y) >= 1;
    assert In(k, TMod(x, y));
    DivShrinks(Abs(x), Abs(y));
    var q := Abs(x) / Abs(y);
    var r := Abs(x) % Abs(y);
    assert 0 <= q <= h && 0 <= r < Abs(y);
    assert Abs(x) == q * Abs(y) + r;
    if q <= h - 1 {
      assert TDiv(x, y) == q || TDiv(x, y) == 0 - q;
      assert In(k, TDiv(x, y));
    } else {
      assert q == h;
      assert q * Abs(y) <= Abs(x) <= h;
      assert Abs(y) == 1 by {
        if Abs(y) >= 2 {
          MulMono(2, Abs(y), h);
          assert 2 * h <= Abs(y) * h;
          assert false;
        }
      }
      assert r == 0;
      assert Abs(x) == h;
      assert x == Min(k);
      if x != Min(k) || y != -1 {
        assert y != -1;
        assert y == 1;
        assert (x < 0) != (y < 0);
        assert TDiv(x, y) == 0 - q;
        assert In(k, TDiv(x, y));
      }
    }
  }

  // Away from Min / -1, Go's quotient and remainder are the truncated ones.
  lemma {:induction false} {:vcs_split_on_every_assert} GoDivIsTrunc(k: Kind, x: int, y: int)
    requires k.Valid() && In(k, x) && In(k, y) && y != 0
    requires x != Min(k) || y != -1
    ensures GoDiv(k, x, y) == TDiv(x, y)
    ensures GoMod(k, x, y) == TMod(x, y)
  {
    if k.sign == Unsigned {
      assert x >= 0 && y > 0;
      assert Abs(x) == x && Abs(y) == y;
      assert GoDiv(k, x, y) == x / y;
      assert TDiv(x, y) == x / y;
      assert x == y * (x / y) + x % y;
      assert TMod(x, y) == x % y;
      assert GoMod(k, x, y) == Wrap(k, x % y);
      DivShrinks(x, y);
      assert In(k, x % y);
      WrapIsIn(k, x % y);
      assert Wrap(k, x % y) == x % y;
    } else {
      if x != Min(k) || y != -1 {
        TruncInKind(k, x, y);
      }
      TruncDivMod(x, y);
      assert GoDiv(k, x, y) == Wrap(k, TDiv(x, y));
      assert In(k, TMod(x, y));
      if x != Min(k) || y != -1 {
        assert In(k, TDiv(x, y));
        WrapIsIn(k, TDiv(x, y));
        assert GoDiv(k, x, y) == TDiv(x, y);
      }
      WrapIsIn(k, TMod(x, y));
      assert Wrap(k, TMod(x, y)) == TMod(x, y);
      assert x - GoDiv(k, x, y) * y == TMod(x, y);
      assert GoMod(k, x, y) == TMod(x, y);
    }
  }

  // The wrapped division: Min / -1 is Min, and its remainder is zero.
  lemma {:induction false} GoDivMinMinusOne(k: Kind)
    requires k.Valid() && k.sign == Signed
    ensures GoDiv(k, Min(k), -1) == Min(k)
    ensures GoMod(k, Min(k), -1) == 0
  {
    KindBounds(k);
    assert Min(k) == 0 - Half(k) && Size(k) == 2 * Half(k);
    assert Half(k) - Min(k) == Size(k);
    ModAddMultiple(0, 1, Size(k));
    assert Wrap(k, Half(k)) == Min(k);
    TruncDivMod(Min(k), -1);
    assert TDiv(Min(k), -1) == Half(k);
    assert Min(k) * -1 == Half(k);
    assert Min(k) - Half(k) == 0 - Size(k);
    ModAddMultiple(0, 0 - 1, Size(k));
    assert (0 - Size(k)) % Size(k) == 0;
    KindBounds(k);
    assert In(k, 0);
    WrapCongruent(k, 0 - Size(k), 0);
  }

  // -------------------------------------------------------------------------
  // 3. Checked and saturating arithmetic (integer.go)
  // -------------------------------------------------------------------------

  // What a checked operation returns in Go: a result and whether it is real.
  datatype Outcome = Outcome(result: int, ok: bool)

  // What a checked operation promises: the mathematical result and true when
  // it is a value of the kind, zero and false otherwise.
  ghost function {:induction false} CheckedSpec(k: Kind, x: int): Outcome
    requires k.Valid()
  {
    if In(k, x) then Outcome(x, true) else Outcome(0, false)
  }

  // Go's CheckedAdd.
  function {:induction false} CheckedAdd(k: Kind, a: int, b: int): Outcome
    requires k.Valid() && In(k, a) && In(k, b)
    ensures var want := CheckedSpec(k, a + b); CheckedAdd(k, a, b) == want
  {
    if k.sign == Signed then
      (if (b > 0 && a > Max(k) - b) || (b < 0 && a < Min(k) - b) then Outcome(0, false)
       else Outcome(Wrap(k, a + b), true))
    else if a > Max(k) - b then Outcome(0, false)
    else Outcome(Wrap(k, a + b), true)
  }

  // Go's CheckedSubtract.
  function {:induction false} CheckedSubtract(k: Kind, a: int, b: int): Outcome
    requires k.Valid() && In(k, a) && In(k, b)
    ensures var want := CheckedSpec(k, a - b); CheckedSubtract(k, a, b) == want
  {
    if k.sign == Signed then
      (if (b > 0 && a < Min(k) + b) || (b < 0 && a > Max(k) + b) then Outcome(0, false)
       else Outcome(Wrap(k, a - b), true))
    else if a < b then Outcome(0, false)
    else Outcome(Wrap(k, a - b), true)
  }

  // Go's CheckedMultiply, with Go's local result written out as the wrapped
  // product it is.  The product is a * b reduced to the kind, and the
  // division that tests it is Go's division of the kind, which wraps too.
  function {:induction false} CheckedMultiply(k: Kind, a: int, b: int): Outcome
    requires k.Valid() && In(k, a) && In(k, b)
  {
    if a == 0 || b == 0 then Outcome(0, true)
    else if k.sign == Signed then
      (if (a == Min(k) && b == -1) || (b == Min(k) && a == -1) then Outcome(0, false)
       else if GoDiv(k, Wrap(k, a * b), b) != a then Outcome(0, false)
       else Outcome(Wrap(k, a * b), true))
    else if GoDiv(k, Wrap(k, a * b), a) != b then Outcome(0, false)
    else Outcome(Wrap(k, a * b), true)
  }

  // The signed test, result/b != a on the wrapped product, once Min * -1 has
  // been set aside: it accepts exactly the products that are values of the kind.
  lemma {:induction false} {:vcs_split_on_every_assert} MultiplySignedTest(k: Kind, a: int, b: int)
    requires k.Valid() && k.sign == Signed
    requires In(k, a) && In(k, b) && a != 0 && b != 0
    requires !(a == Min(k) && b == -1) && !(b == Min(k) && a == -1)
    ensures (GoDiv(k, Wrap(k, a * b), b) == a) <==> In(k, a * b)
  {
    var product := Wrap(k, a * b);
    var s := Size(k);
    var h: int := Half(k);
    KindBounds(k);
    WrapSplit(k, a * b);
    var q := (a * b - Min(k)) / s;
    assert a * b == product + q * s;
    assert In(k, a * b) <==> q == 0;
    if In(k, a * b) {
      WrapIsIn(k, a * b);
      assert product == a * b;
      // product / b is not the wrapped Min / -1: a * b == Min with b == -1 asks for a == Half.
      assert product != Min(k) || b != -1 by {
        if product == Min(k) && b == -1 {
          assert a * b == 0 - a;
          assert 0 - a == Min(k);
          assert a == Half(k);
          KindBounds(k);
        }
      }
      GoDivIsTrunc(k, product, b);
      TruncIs(product, b, a, 0);
      assert GoDiv(k, product, b) == a;
    } else {
      assert q != 0;
      assert Abs(b) <= h;
      assert s == 2 * h;
      assert product != Min(k) || b != -1 by {
        if product == Min(k) && b == -1 {
          GoDivMinMinusOne(k);
          assert a == Min(k);
        }
      }
      GoDivIsTrunc(k, product, b);
      TruncDivMod(product, b);
      if GoDiv(k, product, b) == a {
        assert product == a * b + TMod(product, b);
        assert q * s == 0 - TMod(product, b);
        ProductBound(q, s);
        assert q * s >= s || q * s <= -s;
        assert Abs(TMod(product, b)) < Abs(b) <= h;
        assert h < s;
        assert false;
      }
      assert GoDiv(k, product, b) != a;
    }
  }

  // The unsigned test, result/a != b on the wrapped product, accepts exactly
  // the products that are values of the kind.
  lemma {:induction false} {:vcs_split_on_every_assert} MultiplyUnsignedTest(k: Kind, a: int, b: int)
    requires k.Valid() && k.sign == Unsigned
    requires In(k, a) && In(k, b) && a != 0 && b != 0
    ensures (GoDiv(k, Wrap(k, a * b), a) == b) <==> In(k, a * b)
  {
    var product := Wrap(k, a * b);
    var s := Size(k);
    KindBounds(k);
    assert Min(k) == 0;
    WrapSplit(k, a * b);
    var q := a * b / s;
    assert a * b == product + q * s;
    assert In(k, a * b) <==> q == 0;
    assert a >= 1 && b >= 1 && s >= 4;
    assert q >= 0;
    if In(k, a * b) {
      WrapIsIn(k, a * b);
      assert product == a * b;
      DivExact(b, a);
      assert product / a == b;
      GoDivIn(k, product, a);
      assert GoDiv(k, product, a) == b;
    } else {
      assert q >= 1;
      assert q * s >= s;
      GoDivIn(k, product, a);
      if GoDiv(k, product, a) == b {
        assert product == a * b + product % a;
        assert product % a >= 0;
        // product + q * s == a * b, so q * s + product % a == 0.
        assert q * s + product % a == 0;
        assert false;
      }
      assert GoDiv(k, product, a) != b;
    }
  }

  // The same test with the two factors interchanged: for a signed kind,
  // away from Min * -1, dividing the wrapped product by a and comparing
  // with b accepts exactly the products Go's test (dividing by b) does.
  // Go tests with b; a mutant that tests with a is the same program.
  lemma {:induction false} {:vcs_split_on_every_assert} MultiplySignedTestSwapped(k: Kind, a: int, b: int)
    requires k.Valid() && k.sign == Signed
    requires In(k, a) && In(k, b) && a != 0 && b != 0
    requires !(a == Min(k) && b == -1) && !(b == Min(k) && a == -1)
    ensures (GoDiv(k, Wrap(k, a * b), a) == b) <==> In(k, a * b)
  {
    MultiplySignedTest(k, b, a);
  }

  lemma {:induction false} {:vcs_split_on_every_assert} CheckedMultiplyCorrect(k: Kind, a: int, b: int)
    requires k.Valid() && In(k, a) && In(k, b)
    ensures var want := CheckedSpec(k, a * b); CheckedMultiply(k, a, b) == want
  {
    KindBounds(k);
    if a == 0 || b == 0 {
      assert a * b == 0;
      assert In(k, a * b);
      assert CheckedMultiply(k, a, b) == Outcome(0, true);
      assert CheckedSpec(k, a * b) == Outcome(0, true);
    } else if k.sign == Signed {
      if (a == Min(k) && b == -1) || (b == Min(k) && a == -1) {
        assert a * b == Half(k);
        assert Max(k) + 1 == Half(k);
        assert !In(k, a * b);
        assert CheckedMultiply(k, a, b) == Outcome(0, false);
        assert CheckedSpec(k, a * b) == Outcome(0, false);
      } else {
        MultiplySignedTest(k, a, b);
        if In(k, a * b) {
          WrapIsIn(k, a * b);
          assert GoDiv(k, Wrap(k, a * b), b) == a;
          assert Wrap(k, a * b) == a * b;
          assert CheckedMultiply(k, a, b) == Outcome(a * b, true);
          assert CheckedSpec(k, a * b) == Outcome(a * b, true);
        } else {
          assert GoDiv(k, Wrap(k, a * b), b) != a;
          assert CheckedMultiply(k, a, b) == Outcome(0, false);
          assert CheckedSpec(k, a * b) == Outcome(0, false);
        }
      }
    } else {
      MultiplyUnsignedTest(k, a, b);
      if In(k, a * b) {
        WrapIsIn(k, a * b);
        assert GoDiv(k, Wrap(k, a * b), a) == b;
        assert Wrap(k, a * b) == a * b;
        assert CheckedMultiply(k, a, b) == Outcome(a * b, true);
        assert CheckedSpec(k, a * b) == Outcome(a * b, true);
      } else {
        assert GoDiv(k, Wrap(k, a * b), a) != b;
        assert CheckedMultiply(k, a, b) == Outcome(0, false);
        assert CheckedSpec(k, a * b) == Outcome(0, false);
      }
    }
  }

  // Go's SaturatingAdd: the sum, or the bound it went past.
  function {:induction false} SaturatingAdd(k: Kind, a: int, b: int): int
    requires k.Valid() && In(k, a) && In(k, b)
    ensures SaturatingAdd(k, a, b) == Clamp(k, a + b)
  {
    var o := CheckedAdd(k, a, b);
    if o.ok then o.result else if b > 0 then Max(k) else Min(k)
  }

  // Go's SaturatingSubtract.
  function {:induction false} SaturatingSubtract(k: Kind, a: int, b: int): int
    requires k.Valid() && In(k, a) && In(k, b)
    ensures SaturatingSubtract(k, a, b) == Clamp(k, a - b)
  {
    var o := CheckedSubtract(k, a, b);
    if o.ok then o.result else if b > 0 then Min(k) else Max(k)
  }

  // Go's SaturatingMultiply: the product, or the bound it went past, which is
  // Min exactly when the signs differ.
  function {:induction false} SaturatingMultiply(k: Kind, a: int, b: int): int
    requires k.Valid() && In(k, a) && In(k, b)
  {
    var o := CheckedMultiply(k, a, b);
    if o.ok then o.result
    else if k.sign == Signed && (a < 0) != (b < 0) then Min(k)
    else Max(k)
  }

  lemma {:induction false} {:vcs_split_on_every_assert} SaturatingMultiplyCorrect(k: Kind, a: int, b: int)
    requires k.Valid() && In(k, a) && In(k, b)
    ensures SaturatingMultiply(k, a, b) == Clamp(k, a * b)
  {
    KindBounds(k);
    CheckedMultiplyCorrect(k, a, b);
    var o := CheckedMultiply(k, a, b);
    if o.ok {
      assert In(k, a * b);
      assert Clamp(k, a * b) == a * b;
      assert SaturatingMultiply(k, a, b) == a * b;
    } else {
      assert !In(k, a * b);
      if k.sign == Signed && (a < 0) != (b < 0) {
        assert a * b < 0;
        assert a * b < Min(k);
        assert Clamp(k, a * b) == Min(k);
        assert SaturatingMultiply(k, a, b) == Min(k);
      } else {
        if k.sign == Signed {
          if a < 0 {
            assert b < 0;
          } else if b < 0 {
            assert a >= 0;
          }
        }
        assert a * b >= 0;
        assert a * b > Max(k);
        assert Clamp(k, a * b) == Max(k);
        assert SaturatingMultiply(k, a, b) == Max(k);
      }
    }
  }

  // Go's CheckedConvert: value as a To value, unless that would wrap.
  function {:induction false} CheckedConvert(to: Kind, from: Kind, value: int): Outcome
    requires to.Valid() && from.Valid() && In(from, value)
  {
    if from.sign == Signed then
      (if to.sign == Signed then
         (if from.bits > to.bits && (value < Min(to) || value > Max(to)) then Outcome(0, false)
          else Outcome(Wrap(to, value), true))
       else if value < 0 || value > Max(to) then Outcome(0, false)
       else Outcome(Wrap(to, value), true))
    else if to.sign == Signed then
      (if value > Max(to) then Outcome(0, false) else Outcome(Wrap(to, value), true))
    else if value > Max(to) then Outcome(0, false)
    else Outcome(Wrap(to, value), true)
  }

  // A signed kind of at least the source's width holds every value of a signed
  // source, which is why Go tests nothing in that case.
  lemma {:induction false} SignedFits(to: Kind, from: Kind, value: int)
    requires to.Valid() && from.Valid()
    requires to.sign == Signed && from.sign == Signed
    requires from.bits <= to.bits
    requires In(from, value)
    ensures In(to, value)
  {
    Pow2Mono(from.bits - 1, to.bits - 1);
    KindBounds(to);
    KindBounds(from);
  }

  lemma {:induction false} {:vcs_split_on_every_assert} CheckedConvertCorrect(to: Kind, from: Kind, value: int)
    requires to.Valid() && from.Valid() && In(from, value)
    ensures var want := CheckedSpec(to, value); CheckedConvert(to, from, value) == want
  {
    if from.sign == Signed && to.sign == Signed && from.bits <= to.bits {
      SignedFits(to, from, value);
      assert In(to, value);
    }
    if In(to, value) {
      WrapIsIn(to, value);
      assert Wrap(to, value) == value;
      if from.sign == Signed && to.sign == Signed {
        assert !(from.bits > to.bits && (value < Min(to) || value > Max(to)));
      } else if from.sign == Signed {
        assert !(value < 0 || value > Max(to));
      } else {
        assert !(value > Max(to));
      }
      assert CheckedConvert(to, from, value) == Outcome(value, true);
      assert CheckedSpec(to, value) == Outcome(value, true);
    } else {
      assert CheckedSpec(to, value) == Outcome(0, false);
      if from.sign == Signed && to.sign == Signed {
        assert from.bits > to.bits;
        assert value < Min(to) || value > Max(to);
      } else if from.sign == Signed {
        assert value < 0 || value > Max(to);
      } else {
        assert value > Max(to);
      }
      assert CheckedConvert(to, from, value) == Outcome(0, false);
    }
  }

  // Go's SaturatingConvert: the nearest value of the target kind.
  function {:induction false} SaturatingConvert(to: Kind, from: Kind, value: int): int
    requires to.Valid() && from.Valid() && In(from, value)
  {
    var o := CheckedConvert(to, from, value);
    if o.ok then o.result
    else if from.sign == Signed && value < 0 then Min(to)
    else Max(to)
  }

  lemma {:induction false} {:vcs_split_on_every_assert} SaturatingConvertCorrect(to: Kind, from: Kind, value: int)
    requires to.Valid() && from.Valid() && In(from, value)
    ensures SaturatingConvert(to, from, value) == Clamp(to, value)
  {
    KindBounds(to);
    CheckedConvertCorrect(to, from, value);
    var o := CheckedConvert(to, from, value);
    if o.ok {
      assert In(to, value);
      assert Clamp(to, value) == value;
      assert SaturatingConvert(to, from, value) == value;
    } else if from.sign == Signed && value < 0 {
      assert Min(to) <= 0;
      assert value < Min(to);
      assert Clamp(to, value) == Min(to);
      assert SaturatingConvert(to, from, value) == Min(to);
    } else {
      assert Min(to) <= 0;
      assert value >= 0;
      assert value > Max(to);
      assert Clamp(to, value) == Max(to);
      assert SaturatingConvert(to, from, value) == Max(to);
    }
  }

  // -------------------------------------------------------------------------
  // 4. Modulo and GCD (number.go)
  // -------------------------------------------------------------------------

  // The Euclidean remainder of x by y (y positive): at least 0 and below
  // y, and x less a multiple of y.
  ghost predicate {:induction false} IsRemainder(x: int, y: int, r: int) {
    0 <= r < y && (x - r) % y == 0
  }

  // For nonnegative operands Go's % is the Euclidean remainder.
  lemma {:induction false} NonnegRemainder(x: int, y: int)
    requires x >= 0 && y > 0
    ensures IsRemainder(x, y, TMod(x, y))
    ensures TMod(x, y) == x % y
  {
    TruncDivMod(x, y);
    assert Abs(x) == x && Abs(y) == y;
    ModUnique(x, y, x / y, x % y);
    assert TMod(x, y) == x % y;
    var d := x - x % y;
    assert d == y * (x / y);
    ModUnique(d, y, x / y, 0);
  }

  // What Modulo returns: a value and an error code — 0 for a result, 1 for
  // ErrDivideByZero, 2 for ErrNegative.
  datatype ModOutcome = ModOutcome(value: int, err: int)

  // Go's Modulo.  The remainder is Go's % of the kind, raised by the
  // divisor when it came out negative.
  function {:induction false} Modulo(k: Kind, x: int, y: int): ModOutcome
    requires k.Valid() && In(k, x) && In(k, y)
  {
    if y == 0 then ModOutcome(0, 1)
    else if k.sign == Signed && y < 0 then ModOutcome(0, 2)
    else
      var result := TMod(x, y);
      var raised := if k.sign == Signed && result < 0 then result + y else result;
      ModOutcome(raised, 0)
  }

  // The result is the Euclidean remainder, and the errors are exactly the
  // two documented ones.
  lemma {:induction false} {:vcs_split_on_every_assert} ModuloCorrect(k: Kind, x: int, y: int)
    requires k.Valid() && In(k, x) && In(k, y)
    ensures var r := Modulo(k, x, y);
            (y == 0 ==> r == ModOutcome(0, 1)) &&
            (y != 0 && k.sign == Signed && y < 0 ==> r == ModOutcome(0, 2)) &&
            (r.err == 0 ==> y > 0 && IsRemainder(x, y, r.value))
  {
    if y != 0 && (k.sign == Unsigned || y > 0) {
      if k.sign == Unsigned {
        assert x >= 0;
        NonnegRemainder(x, y);
      } else {
        TruncDivMod(x, y);
        assert TMod(x, y) == x - TDiv(x, y) * y;
        if TMod(x, y) < 0 {
          var raised := TMod(x, y) + y;
          assert 0 < raised < y;
          assert x - raised == y * (TDiv(x, y) - 1);
          ModUnique(x - raised, y, TDiv(x, y) - 1, 0);
        } else {
          assert x - TMod(x, y) == y * TDiv(x, y);
          ModUnique(x - TMod(x, y), y, TDiv(x, y), 0);
        }
      }
    }
  }

  // d divides x (d positive).
  ghost predicate {:induction false} Divides(d: int, x: int) {
    d > 0 && x % d == 0
  }

  // A divisor of a positive number is at most that number.
  lemma {:induction false} DivisorAtMost(d: int, x: int)
    requires Divides(d, x) && x > 0
    ensures d <= x
  {
    DivShrinks(x, d);
  }

  // Divisibility passes to integer combinations.
  lemma {:induction false} DividesCombination(d: int, x: int, y: int, p: int, q: int)
    requires Divides(d, x) && Divides(d, y)
    ensures Divides(d, p * x + q * y)
  {
    ModUnique(x, d, x / d, 0);
    ModUnique(y, d, y / d, 0);
    var s := p * (x / d) + q * (y / d);
    assert p * x + q * y == d * s;
    ModUnique(p * x + q * y, d, s, 0);
  }

  // g is the greatest common divisor of x and y: x and y nonnegative, g a
  // common divisor that is at least every common divisor — and 0 exactly
  // for gcd(0, 0).
  ghost predicate {:induction false} IsGcd(x: int, y: int, g: int) {
    x >= 0 && y >= 0 && g >= 0 &&
    (if x == 0 && y == 0 then g == 0
     else Divides(g, x) && Divides(g, y) && (forall d: int :: Divides(d, x) && Divides(d, y) ==> d <= g))
  }

  // gcd(x, 0) is x.
  lemma {:induction false} IsGcdZero(x: int)
    requires x >= 0
    ensures IsGcd(x, 0, x)
  {
    if x > 0 {
      forall d: int | Divides(d, x) && Divides(d, 0)
        ensures d <= x
      {
        DivisorAtMost(d, x);
      }
    }
  }

  // A greatest common divisor is a divisor of a nonzero one of its
  // arguments, so it is at most the larger bound they both fit under.
  lemma {:induction false} IsGcdAtMost(x: int, y: int, g: int, m: int)
    requires IsGcd(x, y, g)
    requires 0 <= x <= m && 0 <= y <= m
    ensures g <= m
  {
    if x > 0 {
      DivisorAtMost(g, x);
    } else if y > 0 {
      DivisorAtMost(g, y);
    }
  }

  // Euclid's step, first half: for y > 0, a common divisor of x and y
  // divides the remainder x % y, and one of y and the remainder divides x.
  lemma {:induction false} CommonDivisorsStep(x: int, y: int)
    requires x >= 0 && y > 0
    ensures forall d: int :: Divides(d, x) && Divides(d, y) <==> Divides(d, y) && Divides(d, x % y)
  {
    var r := x % y;
    assert x == y * (x / y) + r;
    forall d: int | Divides(d, x) && Divides(d, y)
      ensures Divides(d, r)
    {
      DividesCombination(d, x, y, 1, 0 - (x / y));
    }
    forall d: int | Divides(d, y) && Divides(d, r)
      ensures Divides(d, x)
    {
      DividesCombination(d, y, r, x / y, 1);
    }
  }

  // Euclid's step: for y > 0, x and y have the same common divisors as y
  // and x % y, so the same greatest common divisor.
  lemma {:induction false} IsGcdStep(x: int, y: int, g: int)
    requires x >= 0 && y > 0
    ensures IsGcd(x, y, g) <==> IsGcd(y, x % y, g)
  {
    CommonDivisorsStep(x, y);
    var r := x % y;
    assert 0 <= r < y;
    if IsGcd(x, y, g) {
      assert Divides(g, y) && Divides(g, r);
      forall d: int | Divides(d, y) && Divides(d, r)
        ensures d <= g
      {
      }
    } else if IsGcd(y, r, g) {
      assert Divides(g, x) && Divides(g, y);
      forall d: int | Divides(d, x) && Divides(d, y)
        ensures d <= g
      {
      }
    }
  }

  // Every pair of nonnegative integers has a greatest common divisor: by
  // induction on y, through Euclid's step (the remainder is below y).
  lemma GcdExists(x: int, y: int)
    requires x >= 0 && y >= 0
    ensures exists g: int :: IsGcd(x, y, g)
    decreases y
  {
    if y == 0 {
      IsGcdZero(x);
    } else {
      var r := x % y;
      assert 0 <= r < y;
      GcdExists(y, r);
      var g: int :| IsGcd(y, r, g);
      IsGcdStep(x, y, g);
    }
  }

  // The greatest common divisor of two nonnegative integers.
  ghost function GcdOf(x: int, y: int): int
    requires x >= 0 && y >= 0
    ensures IsGcd(x, y, GcdOf(x, y))
  {
    assert exists g: int :: IsGcd(x, y, g) by {
      GcdExists(x, y);
    }
    var g: int :| IsGcd(x, y, g);
    g
  }

  // Go's loop in GCD, x, y = y, x % y until y is zero.
  function {:induction false} GCDLoop(x: nat, y: nat): nat
    decreases y
  {
    if y == 0 then x else GCDLoop(y, x % y)
  }

  lemma GCDLoopIsGcd(x: nat, y: nat)
    ensures IsGcd(x, y, GCDLoop(x, y))
    decreases y
  {
    if y == 0 {
      IsGcdZero(x);
    } else {
      GCDLoopIsGcd(y, x % y);
      IsGcdStep(x, y, GCDLoop(y, x % y));
    }
  }

  // Go's GCD: Euclid's algorithm on |a| and |b| (Go's magnitude, which
  // also handles |Min|), and ErrOverflow — ok false — for a signed kind
  // whose greatest common divisor is not a value of the kind.
  function {:induction false} GCD(k: Kind, a: int, b: int): Outcome
    requires k.Valid() && In(k, a) && In(k, b)
  {
    var g := GCDLoop(Abs(a), Abs(b));
    if k.sign == Signed && g > Max(k) then Outcome(0, false) else Outcome(g, true)
  }

  // The result is the greatest common divisor of |a| and |b| whenever that
  // is a value of the kind, and overflow is reported exactly when it is not.
  lemma {:induction false} {:vcs_split_on_every_assert} GCDCorrect(k: Kind, a: int, b: int)
    requires k.Valid() && In(k, a) && In(k, b)
    ensures var r := GCD(k, a, b);
            var g := GcdOf(Abs(a), Abs(b));
            (r.ok ==> r.result == g) && (r.ok <==> In(k, g)) &&
            (!r.ok ==> g > Max(k) && k.sign == Signed)
  {
    var g := GcdOf(Abs(a), Abs(b));
    GCDLoopIsGcd(Abs(a), Abs(b));
    assert GCDLoop(Abs(a), Abs(b)) == g;
    var m := if k.sign == Signed then Max(k) + 1 else Max(k);
    IsGcdAtMost(Abs(a), Abs(b), g, m);
    KindBounds(k);
    if k.sign == Unsigned {
      assert g <= Max(k);
    }
  }
}
