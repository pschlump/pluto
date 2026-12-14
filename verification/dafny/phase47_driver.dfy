include "cuckoo_filter.dfy"

method Main()
{
  CuckooFilter.CheckModel();
  print "duplicate ", CuckooFilter.DuplicateAllowed(7), " ", CuckooFilter.DuplicateAllowed(8), "\n";
}
