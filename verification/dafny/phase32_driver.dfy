include "lzma_xz.dfy"

module Phase32Driver {
  import L = LZMAXZ

  function ParseNat(s: string): nat {
    if s == "" then 0
    else if s[|s|-1] < '0' || s[|s|-1] > '9' then 0
    else ParseNat(s[..|s|-1]) * 10 + (s[|s|-1] as int - '0' as int) as nat
  }

  function SplitCommaAcc(s: string, current: string): seq<string>
    decreases |s|
  {
    if s == "" then [current]
    else if s[0] == ',' then [current] + SplitCommaAcc(s[1..], "")
    else SplitCommaAcc(s[1..], current + [s[0]])
  }

  function ParseBytes(s: string): seq<nat> {
    var fields := SplitCommaAcc(s, "");
    if fields == [""] then [] else ParseByteFields(fields)
  }

  function ParseByteFields(fields: seq<string>): seq<nat> {
    if fields == [] then [] else [ParseNat(fields[0]) % 256] + ParseByteFields(fields[1..])
  }

  method Main(args: seq<string>) {
    if |args| < 2 { return; }
    if args[1] == "dist" {
      if |args| < 3 { return; }
      var d := ParseNat(args[2]);
      var slot := L.DistSlot(d);
      print slot, ",", L.SlotBase(slot), ",", L.SlotFooterBits(slot), "\n";
    } else if args[1] == "vli" {
      if |args| < 3 { return; }
      var decoded := L.VLI(ParseBytes(args[2]));
      print decoded.0, ",", decoded.1, "\n";
    } else if args[1] == "props" {
      if |args| < 3 { return; }
      var props := ParseNat(args[2]);
      if !L.ValidProperties(props) { return; }
      L.PropertiesRoundTrip(props);
      print L.Pb(props), ",", L.Lp(props), ",", L.Lc(props), "\n";
    } else if args[1] == "lzma2" {
      if |args| < 5 { return; }
      var control := ParseNat(args[2]);
      var middle := ParseNat(args[3]);
      var low := ParseNat(args[4]);
      if control < 128 || control >= 256 || middle >= 256 || low >= 256 { return; }
      print L.LZMA2Reset(control), ",", L.UnpackedSize(control,middle,low), "\n";
    }
  }
}
