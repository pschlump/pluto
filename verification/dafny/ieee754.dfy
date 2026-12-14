module IEEE754Assurance {
  datatype Float = Num(value: real) | PosInf | NegInf | NaN
  datatype Zero = PositiveZero | NegativeZero

  function Round(x: real): real { x }

  predicate IsZero(x: Float) {
    x.Num? && x.value == 0.0
  }

  function Neg(x: Float): Float {
    match x
    case Num(v) => Num(-v)
    case PosInf => NegInf
    case NegInf => PosInf
    case NaN => NaN
  }

  function Sub(x: Float, y: Float): Float {
    match (x, y)
    case (NaN, _) => NaN
    case (_, NaN) => NaN
    case (Num(a), Num(b)) => Num(a - b)
    case (PosInf, PosInf) => NaN
    case (NegInf, NegInf) => NaN
    case (PosInf, _) => PosInf
    case (NegInf, _) => NegInf
    case (_, PosInf) => NegInf
    case (_, NegInf) => PosInf
  }

  function Prod(x: Float, y: Float): Float {
    match (x, y)
    case (NaN, _) => NaN
    case (_, NaN) => NaN
    case (Num(a), Num(b)) => Num(Round(a * b))
    case (Num(a), PosInf) => if a > 0.0 then PosInf else if a < 0.0 then NegInf else NaN
    case (Num(a), NegInf) => if a > 0.0 then NegInf else if a < 0.0 then PosInf else NaN
    case (PosInf, Num(b)) => if b > 0.0 then PosInf else if b < 0.0 then NegInf else NaN
    case (NegInf, Num(b)) => if b > 0.0 then NegInf else if b < 0.0 then PosInf else NaN
    case (PosInf, PosInf) => PosInf
    case (PosInf, NegInf) => NegInf
    case (NegInf, PosInf) => NegInf
    case (NegInf, NegInf) => PosInf
  }

  predicate Less(x: Float, y: Float) {
    (x.Num? && y.Num? && x.value < y.value) ||
    (x.NegInf? && !y.NegInf? && !y.NaN?) ||
    (!x.NegInf? && !x.NaN? && y.PosInf?)
  }

  predicate Greater(x: Float, y: Float) {
    Less(y, x)
  }

  datatype FPoint = FPoint(x: Float, y: Float)

  function Area(a: FPoint, b: FPoint, c: FPoint): Float {
    Sub(Prod(Sub(b.x, a.x), Sub(c.y, a.y)),
        Prod(Sub(b.y, a.y), Sub(c.x, a.x)))
  }

  function CCW(a: FPoint, b: FPoint, c: FPoint): int {
    var area := Area(a, b, c);
    if Greater(area, Num(0.0)) then 1
    else if Less(area, Num(0.0)) then -1
    else 0
  }

  lemma ProdNum(a: real, b: real)
    ensures Prod(Num(a), Num(b)) == Num(Round(a * b))
  {}

  lemma ProdCommutative(x: Float, y: Float)
    ensures Prod(x, y) == Prod(y, x)
  {
    match x {
      case Num(v) => match y {
        case Num(w) => {
          ProdNum(v, w);
          ProdNum(w, v);
          assert v * w == w * v;
        }
        case PosInf => {}
        case NegInf => {}
        case NaN => {}
      }
      case PosInf => match y {
        case Num(w) => {}
        case PosInf => {}
        case NegInf => {}
        case NaN => {}
      }
      case NegInf => match y {
        case Num(w) => {}
        case PosInf => {}
        case NegInf => {}
        case NaN => {}
      }
      case NaN => {}
    }
  }

  lemma SubSelf(x: Float)
    ensures Sub(x, x).Num? ==> Sub(x, x).value == 0.0
    ensures !Sub(x, x).Num? ==> Sub(x, x).NaN?
  {}

  lemma DegenerateCCW(a: FPoint, b: FPoint)
    ensures CCW(a, b, b) == 0
  {
    ProdCommutative(Sub(b.x, a.x), Sub(b.y, a.y));
    SubSelf(Prod(Sub(b.x, a.x), Sub(b.y, a.y)));
  }

  lemma NaNPointIsCollinear(a: FPoint, b: FPoint, c: FPoint)
    requires a.x.NaN? || a.y.NaN? || b.x.NaN? || b.y.NaN? || c.x.NaN? || c.y.NaN?
    ensures CCW(a, b, c) == 0
  {}

  function SignedMin(x: Zero, y: Zero): Zero {
    if x.NegativeZero? || y.NegativeZero? then NegativeZero else PositiveZero
  }

  function SignedMax(x: Zero, y: Zero): Zero {
    if x.PositiveZero? || y.PositiveZero? then PositiveZero else NegativeZero
  }

  lemma SignedZeroExtrema(x: Zero, y: Zero)
    ensures SignedMin(x, y).NegativeZero? <==> x.NegativeZero? || y.NegativeZero?
    ensures SignedMax(x, y).PositiveZero? <==> x.PositiveZero? || y.PositiveZero?
  {}

  function Abs(x: real): real {
    if x < 0.0 then -x else x
  }

  lemma AbsNonnegative(x: real)
    ensures Abs(x) >= 0.0
  {}

  lemma AbsMul(x: real, y: real)
    ensures Abs(x * y) == Abs(x) * Abs(y)
  {}

  lemma AbsTriangle(x: real, y: real)
    ensures Abs(x + y) <= Abs(x) + Abs(y)
  {}

  lemma MultiplyUpperBound(x: real, upper: real, factor: real)
    requires 0.0 <= x <= upper
    requires factor >= 0.0
    ensures x * factor <= upper * factor
  {}

  lemma ErrorFactorBound(e: real, d: real, u: real)
    requires 0.0 <= u
    requires Abs(e) <= u && Abs(d) <= u
    ensures Abs(e + d + e * d) <= 2.0 * u + u * u
  {
    AbsTriangle(e, d + e * d);
    AbsTriangle(d, e * d);
    calc {
      Abs(e * d);
      == { AbsMul(e, d); } Abs(e) * Abs(d);
      <= { MultiplyUpperBound(Abs(e), u, Abs(d)); } u * Abs(d);
      <= { MultiplyUpperBound(Abs(d), u, u); } u * u;
    }
  }

  lemma TwoRoundingIdentity(x: real, y: real, exact: real, computed: real,
                            e: real, d: real)
    requires computed == (x + y * (1.0 + e)) * (1.0 + d)
    ensures computed - (exact + y) ==
      (x - exact) * (1.0 + d) + exact * d + y * (e + d + e * d)
  {}

  lemma FirstErrorTerm(x: real, exact: real, d: real, u: real)
    requires u >= 0.0 && Abs(d) <= u
    ensures Abs((x - exact) * (1.0 + d)) <= Abs(x - exact) * (1.0 + u)
  {
    AbsMul(x - exact, 1.0 + d);
    AbsTriangle(1.0, d);
    MultiplyUpperBound(Abs(d), u, 1.0);
    MultiplyUpperBound(Abs(1.0 + d), 1.0 + u, Abs(x - exact));
  }

  lemma SecondErrorTerm(exact: real, d: real, u: real)
    requires u >= 0.0 && Abs(d) <= u
    ensures Abs(exact * d) <= Abs(exact) * u
  {
    AbsMul(exact, d);
    MultiplyUpperBound(Abs(d), u, Abs(exact));
  }

  lemma ThirdErrorTerm(y: real, e: real, d: real, u: real)
    requires u >= 0.0 && Abs(e) <= u && Abs(d) <= u
    ensures Abs(y * (e + d + e * d)) <= Abs(y) * (2.0 * u + u * u)
  {
    ErrorFactorBound(e, d, u);
    AbsMul(y, e + d + e * d);
    MultiplyUpperBound(Abs(e + d + e * d), 2.0 * u + u * u, Abs(y));
  }

  lemma TwoRoundingError(x: real, y: real, exact: real, computed: real,
                         e: real, d: real, u: real)
    requires 0.0 <= u
    requires Abs(e) <= u && Abs(d) <= u
    requires computed == (x + y * (1.0 + e)) * (1.0 + d)
    ensures Abs(computed - (exact + y)) <=
      Abs(x - exact) * (1.0 + u) + Abs(exact) * u + Abs(y) * (2.0 * u + u * u)
  {
    TwoRoundingIdentity(x, y, exact, computed, e, d);
    FirstErrorTerm(x, exact, d, u);
    SecondErrorTerm(exact, d, u);
    ThirdErrorTerm(y, e, d, u);
    AbsTriangle((x - exact) * (1.0 + d), exact * d + y * (e + d + e * d));
    AbsTriangle(exact * d, y * (e + d + e * d));
  }

  function ErrorBound(n: nat, u: real): real
    requires u >= 0.0
  {
    if n == 0 then 0.0
    else ErrorBound(n - 1, u) * (1.0 + u) + 2.0 * u + u * u
  }

  lemma ErrorBoundNonnegative(n: nat, u: real)
    requires u >= 0.0
    ensures ErrorBound(n, u) >= 0.0
  {
    if n > 0 {
      ErrorBoundNonnegative(n - 1, u);
    }
  }

  lemma ErrorBoundDistribution(n: nat, u: real, terms: real, nextTerm: real)
    requires u >= 0.0
    requires terms >= 0.0 && nextTerm >= 0.0
    ensures ErrorBound(n, u) * terms * (1.0 + u) + terms * u + nextTerm * (2.0 * u + u * u) <=
      ErrorBound(n + 1, u) * (terms + nextTerm)
  {
    ErrorBoundNonnegative(n, u);
    MultiplyUpperBound(ErrorBound(n, u) * (1.0 + u) + u, ErrorBound(n + 1, u), terms);
    MultiplyUpperBound(2.0 * u + u * u, ErrorBound(n + 1, u), nextTerm);
  }

  lemma RoundingFirstTwoTerms(previous: real, exactPrevious: real,
                              u: real, previousAbsTerms: real, n: nat)
    requires u >= 0.0 && previousAbsTerms >= 0.0
    requires Abs(exactPrevious) <= previousAbsTerms
    requires Abs(previous - exactPrevious) <= ErrorBound(n, u) * previousAbsTerms
    ensures Abs(previous - exactPrevious) * (1.0 + u) + Abs(exactPrevious) * u <=
      ErrorBound(n, u) * previousAbsTerms * (1.0 + u) + previousAbsTerms * u
  {
    MultiplyUpperBound(Abs(previous - exactPrevious), ErrorBound(n, u) * previousAbsTerms, 1.0 + u);
    MultiplyUpperBound(Abs(exactPrevious), previousAbsTerms, u);
  }

  lemma RoundingUpperBound(previous: real, exactPrevious: real, term: real,
                           u: real, previousAbsTerms: real, n: nat)
    requires u >= 0.0 && previousAbsTerms >= 0.0
    requires Abs(exactPrevious) <= previousAbsTerms
    requires Abs(previous - exactPrevious) <= ErrorBound(n, u) * previousAbsTerms
    ensures Abs(previous - exactPrevious) * (1.0 + u) + Abs(exactPrevious) * u +
      Abs(term) * (2.0 * u + u * u) <= ErrorBound(n + 1, u) * (previousAbsTerms + Abs(term))
  {
    RoundingFirstTwoTerms(previous, exactPrevious, u, previousAbsTerms, n);
    ErrorBoundDistribution(n, u, previousAbsTerms, Abs(term));
  }

  lemma RoundingStepBound(previous: real, exactPrevious: real, term: real,
                          next: real, e: real, d: real, u: real,
                          previousAbsTerms: real, n: nat)
    requires u >= 0.0
    requires Abs(e) <= u && Abs(d) <= u
    requires previousAbsTerms >= 0.0
    requires Abs(exactPrevious) <= previousAbsTerms
    requires Abs(previous - exactPrevious) <= ErrorBound(n, u) * previousAbsTerms
    requires next == (previous + term * (1.0 + e)) * (1.0 + d)
    ensures Abs(next - (exactPrevious + term)) <=
      ErrorBound(n + 1, u) * (previousAbsTerms + Abs(term))
  {
    TwoRoundingError(previous, term, exactPrevious, next, e, d, u);
    RoundingUpperBound(previous, exactPrevious, term, u, previousAbsTerms, n);
  }

  lemma WelfordRoundingStep(previousMean: real, exactMean: real, observation: real,
                            nextMean: real, e: real, d: real, u: real,
                            scale: real, n: nat)
    requires u >= 0.0
    requires Abs(e) <= u && Abs(d) <= u
    requires scale >= 0.0
    requires Abs(exactMean) <= scale
    requires Abs(previousMean - exactMean) <= ErrorBound(n, u) * scale
    requires nextMean == (previousMean + observation * (1.0 + e)) * (1.0 + d)
    ensures Abs(nextMean - (exactMean + observation)) <=
      ErrorBound(n + 1, u) * (scale + Abs(observation))
  {
    RoundingStepBound(previousMean, exactMean, observation, nextMean, e, d, u, scale, n);
  }

  lemma FFTButterflyRoundingStep(previous: real, exactPrevious: real, twiddled: real,
                                 next: real, e: real, d: real, u: real,
                                 scale: real, n: nat)
    requires u >= 0.0
    requires Abs(e) <= u && Abs(d) <= u
    requires scale >= 0.0
    requires Abs(exactPrevious) <= scale
    requires Abs(previous - exactPrevious) <= ErrorBound(n, u) * scale
    requires next == (previous + twiddled * (1.0 + e)) * (1.0 + d)
    ensures Abs(next - (exactPrevious + twiddled)) <=
      ErrorBound(n + 1, u) * (scale + Abs(twiddled))
  {
    RoundingStepBound(previous, exactPrevious, twiddled, next, e, d, u, scale, n);
  }

  lemma GaussEliminationRoundingStep(previous: real, exactPrevious: real, correction: real,
                                     next: real, e: real, d: real, u: real,
                                     scale: real, n: nat)
    requires u >= 0.0
    requires Abs(e) <= u && Abs(d) <= u
    requires scale >= 0.0
    requires Abs(exactPrevious) <= scale
    requires Abs(previous - exactPrevious) <= ErrorBound(n, u) * scale
    requires next == (previous + correction * (1.0 + e)) * (1.0 + d)
    ensures Abs(next - (exactPrevious + correction)) <=
      ErrorBound(n + 1, u) * (scale + Abs(correction))
  {
    RoundingStepBound(previous, exactPrevious, correction, next, e, d, u, scale, n);
  }
}
