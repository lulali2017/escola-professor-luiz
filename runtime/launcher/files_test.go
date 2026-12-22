package main
import ("testing";"os";"path/filepath")
func TestPortableFiles(t *testing.T){
 root:=t.TempDir();s:=PortableFiles{Root:root}
 if e:=s.Mkdir("musica/estudos");e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(root,"musica","a.txt"),[]byte("teste"),0600);e!=nil{t.Fatal(e)}
 if e:=s.Copy("musica/a.txt","musica/estudos/b.txt");e!=nil{t.Fatal(e)}
 if e:=s.Copy("musica/a.txt","musica/estudos/b.txt");e==nil{t.Fatal("Sobrescrita aceita")}
 if e:=s.Move("musica/estudos/b.txt","musica/estudos/c.txt");e!=nil{t.Fatal(e)}
 if e:=s.Mkdir("../fora");e==nil{t.Fatal("Caminho externo aceito")}
}
