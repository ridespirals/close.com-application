# Problem

Make a GET request to `https://api.close.com/buildwithus/`, which gives the following response

```json
{
  "traits": [
    "Craftsman",
    "Pragmatic",
    "Curious",
    "Methodical",
    "Driven",
    "Collaborator"
  ],
  "key": "Close-ca3a9960",
  "meta": {
    "description": "Enclosed are some traits that [Joe](https://www.linkedin.com/in/jkemp101/) believes great engineers exhibit. Using the included UTF-8 `key`, construct a JSON array using the lowercase hex digest of the blake2b hash for each trait (digest size=64). POST this bare array back to this endpoint. Example array: [\"1f9ec19c7...57fd27e5\", \"79c72b47088...bf13026c\", ...] If the hashes are correct you will get a Verification ID you should include in your application. 400 responses indicate a problem with the hashes in your array. Note, the key rotates each day around midnight EST."
  }
}
```

# Output
```sh
2026/05/26 15:19:38 main.Traits{Traits:[]string{"Craftsman", "Pragmatic", "Curious", "Methodical", "Driven", "Collaborator"}}
Craftsman
d1d580b942afd407540724367df36406661afb43e04f90e7635d873056467e178e0ee08c38e5b44cbb047e8dcb562a0898dce54a15319e11312434d10cfcba52

Pragmatic
2fa3b13c4dfc51f75957c894af0614e84f20b0e4f663d432386af4218020c12a4a4029e808a7d07d234e4676b737a40bf217e6e75462c33df5c63cf5f4687002

Curious
f40cb2354309c1f9f4f2d3c59191a86c4b7d2366a2e87b8d554efc0147033ff63fad5ea297dfff1ab9a932e53754664c846eb14d949b1309b7b451e1d093553d

Methodical
d9ddf43e386443ae7aad6ad93f091b39cef1270248c0d46352b92b25360c5edc632fd57bb253ce4f08aa04effbf55642a365ca812e9cd9077d1ac002f9967354

Driven
dd4f519deb81abee79c15ea03a5471d79b707d83f952b516811b2ffaa8727c2054e20b0233aeacf43209b56c1870835a411f372494928afb948bd10495926aec

Collaborator
5e8a0e47b0012b49bb276377914b840ad1ec539b422ecbc56c663f5cbfacd756e64ca54b22423f10adc254aacb8523e70499f85c2ad3e85758722a965f0261cb

Final
======
["d1d580b942afd407540724367df36406661afb43e04f90e7635d873056467e178e0ee08c38e5b44cbb047e8dcb562a0898dce54a15319e11312434d10cfcba52","2fa3b13c4dfc51f75957c894af0614e84f20b0e4f663d432386af4218020c12a4a4029e808a7d07d234e4676b737a40bf217e6e75462c33df5c63cf5f4687002","f40cb2354309c1f9f4f2d3c59191a86c4b7d2366a2e87b8d554efc0147033ff63fad5ea297dfff1ab9a932e53754664c846eb14d949b1309b7b451e1d093553d","d9ddf43e386443ae7aad6ad93f091b39cef1270248c0d46352b92b25360c5edc632fd57bb253ce4f08aa04effbf55642a365ca812e9cd9077d1ac002f9967354","dd4f519deb81abee79c15ea03a5471d79b707d83f952b516811b2ffaa8727c2054e20b0233aeacf43209b56c1870835a411f372494928afb948bd10495926aec","5e8a0e47b0012b49bb276377914b840ad1ec539b422ecbc56c663f5cbfacd756e64ca54b22423f10adc254aacb8523e70499f85c2ad3e85758722a965f0261cb"]
```
