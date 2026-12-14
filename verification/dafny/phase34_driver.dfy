include "ppmd.dfy"

method Main()
{
  Ppmd.CheckModel();
  var order := 2;
  while order <= 16
    invariant 2 <= order <= 17
  {
    var memory := 1;
    while memory <= 256
      invariant 1 <= memory <= 257
    {
      var restore := 0;
      while restore <= 1
        invariant 0 <= restore <= 2
      {
        Ppmd.PropsRoundTrip(order, memory, restore);
        var packed := Ppmd.PackProps(order, memory, restore);
        print "props ", order, " ", memory, " ", restore, " ", packed, "\n";
        restore := restore + 1;
      }
      memory := memory + 1;
    }
    order := order + 1;
  }
}
