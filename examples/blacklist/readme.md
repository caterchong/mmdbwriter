xminddb can be used to make ip black/white list.

see `blakclist-small.txt` for example

official `mmdblookup` can be used for query, for example:
```
 mmdblookup --file out.mmdb --ip 1.2.3.4

  {
    "deny": 
      true <boolean>
  }
```

The generated file can be used by nginx  in the same way as official GeoIP file.
