package main
import("archive/zip";"bytes";"fmt";"testing";"os";"path/filepath")
func TestInstallRNAFlow(t *testing.T){
 root:=t.TempDir()
 makeRNA:=func(version string)[]byte{
  var b bytes.Buffer;z:=zip.NewWriter(&b)
  for name,body:=range map[string]string{"index.html":"<p>Teste</p>","manifest.json":fmt.Sprintf(`{"format":"renasce-app","id":"teste-install","name":"Teste","version":%q,"entry":"index.html","permissions":[]}`,version)}{
   w,e:=z.Create(name);if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte(body));e!=nil{t.Fatal(e)}
  };if e:=z.Close();e!=nil{t.Fatal(e)};return b.Bytes()
 }
 a,b:=makeRNA("1.0.0"),makeRNA("1.1.0")
 if d,e:=InstallRNA(root,a,false);e!=nil||d!="new"{t.Fatalf("new: %s %v",d,e)}
 if d,e:=InstallRNA(root,a,false);e!=nil||d!="duplicate"{t.Fatalf("duplicate: %s %v",d,e)}
 if _,e:=InstallRNA(root,b,false);e==nil{t.Fatal("upgrade sem confirmação")}
 if d,e:=InstallRNA(root,b,true);e!=nil||d!="upgrade"{t.Fatalf("upgrade: %s %v",d,e)}
 items,e:=LoadRegistry(root);if e!=nil||len(items)!=1||items[0].Version!="1.1.0"{t.Fatalf("registro: %+v %v",items,e)}
 old,e:=ValidateRNA(a);if e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(root,"packages",old.ID,old.SHA256,"index.html"));e!=nil{t.Fatal("versão anterior ausente",e)}
}
