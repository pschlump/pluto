# r_tree_ts notes

RWMutex twin with snapshot iterators and Lock/NlInsert/NlDelete/NlLen compounds.
Concurrent tests mix insertion and overlap reads, then exercise compound delete
and clear under race.
