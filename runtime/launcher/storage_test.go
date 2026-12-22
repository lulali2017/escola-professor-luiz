package main
import ("testing";"bytes")
func TestPortableStorage(t *testing.T){
 s:=PortableStorage{Root:t.TempDir()}
 data:=[]byte("{\"ok\":true}")
 if e:=s.Write("musica","biblioteca",data);e!=nil{t.Fatal(e)}
 got,e:=s.Read("musica","biblioteca");if e!=nil||!bytes.Equal(got,data){t.Fatal("Leitura inválida",e)}
 if e:=s.Write("../fora","x",data);e==nil{t.Fatal("Caminho inválido aceito")}
 if _,e:=s.Read("outro","biblioteca");e==nil{t.Fatal("Isolamento inválido")}
}
