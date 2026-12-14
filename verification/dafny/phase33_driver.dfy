include "zstd.dfy"

method Main()
{
  Zstd.CheckBlocks();
  var descriptor := 0;
  while descriptor < 256
    invariant 0 <= descriptor <= 256
  {
    print "window ", descriptor, " ", Zstd.FrameWindow(descriptor), "\n";
    descriptor := descriptor + 1;
  }
  var last := 0;
  while last < 2
    invariant 0 <= last <= 2
  {
    var kind := 0;
    while kind < 4
      invariant 0 <= kind <= 4
    {
      var sizes := [0, 1, 17, 65536, 131072];
      var i := 0;
      while i < |sizes|
        invariant 0 <= i <= |sizes|
      {
        var block := Zstd.Block(last == 1, kind, sizes[i]);
        Zstd.BlockRoundTrip(block);
        var decoded := Zstd.DecodeBlockHeader(Zstd.EncodeBlockHeader(block));
        print "block ", Zstd.EncodeBlockHeader(block), " ", last, " ", decoded.kind, " ", decoded.size, "\n";
        i := i + 1;
      }
      kind := kind + 1;
    }
    last := last + 1;
  }
  var value := 4;
  while value < 1000
    invariant 4 <= value <= 1000
  {
    print "offset ", value, " ", Zstd.OffsetValue(value), "\n";
    value := value + 1;
  }
}
