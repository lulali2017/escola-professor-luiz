package main
import("archive/zip";"bytes";"testing")
func TestValidateRNA(t *testing.T){
 manifest:=`{"format":"renasce-app","id":"teste","name":"Teste","version":"1.0.0","entry":"index.html"}`
 for _,tc:=range []struct{name string; paths []string; valid bool}{
 {"valid",[]string{"manifest.json","index.html"},true},
 {"missing entry",[]string{"manifest.json"},false},
 {"traversal",[]string{"manifest.json","index.html","../escape.txt"},false},
 {"absolute",[]string{"manifest.json","index.html","/escape.txt"},false},
 {"reserved",[]string{"manifest.json","index.html","CON.txt"},false},
 {"duplicate",[]string{"manifest.json","index.html","INDEX.HTML"},false},
 {"nested",[]string{"manifest.json","index.html","other.rna"},false},
 {"collision",[]string{"manifest.json","index.html","assets","assets/a.txt"},false},
 {"missing manifest",[]string{"index.html"},false},
 }{t.Run(tc.name,func(t *testing.T){
 var b bytes.Buffer; z:=zip.NewWriter(&b)
 for _,p:=range tc.paths{w,e:=z.Create(p);if e!=nil{t.Fatal(e)};s:="test";if p=="manifest.json"{s=manifest};if _,e=w.Write([]byte(s));e!=nil{t.Fatal(e)}}
 if e:=z.Close();e!=nil{t.Fatal(e)}
 info,e:=ValidateRNA(b.Bytes());if (e==nil)!=tc.valid{t.Fatalf("unexpected result: %v",e)}
 if tc.valid&&(info.ID!="teste"||info.Version!="1.0.0"||len(info.SHA256)!=64){t.Fatalf("invalid identity: %+v",info)}
 })}
}
