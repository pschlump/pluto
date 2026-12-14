include "cache_policies.dfy"

method Main()
{
  CachePolicies.CheckModel();
  var counter := 0;
  while counter <= 255
    invariant 0 <= counter <= 256
  {
    var periodValues := [0, 1, counter, counter + 1, 256];
    var j := 0;
    while j < |periodValues|
      invariant 0 <= j <= |periodValues|
    {
      var periods := periodValues[j];
      print "decay ", counter, " ", periods, " ", CachePolicies.Decay(counter, periods), "\n";
      j := j + 1;
    }
    counter := counter + 1;
  }
  var capacity := 1;
  while capacity <= 512
    invariant 1 <= capacity <= 513
  {
    CachePolicies.WindowBound(capacity);
    print "segments ", capacity, " ", CachePolicies.WindowCap(capacity), " ", CachePolicies.ProtectedCap(capacity), "\n";
    capacity := capacity + 1;
  }
}
