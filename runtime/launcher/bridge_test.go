package main
import ("testing";"net/http/httptest";"strings")
func TestBridge(t *testing.T){
 b,e:=NewBridge(PortableStorage{Root:t.TempDir()});if e!=nil{t.Fatal(e)}
 call:=func(token,origin,body string)int{r:=httptest.NewRequest("POST","http://127.0.0.1:8765/api/storage",strings.NewReader(body));r.Header.Set("Origin",origin);r.Header.Set("X-Renasce-Token",token);r.Header.Set("Content-Type","application/json");w:=httptest.NewRecorder();b.ServeHTTP(w,r);return w.Code}
 body:="{\"action\":\"write\",\"key\":\"teste\",\"data\":{\"ok\":true}}"
 if call("wrong","http://127.0.0.1:8765",body)!=403{t.Fatal("Token inválido aceito")}
 if call(b.token,"https://example.com",body)!=403{t.Fatal("Origem externa aceita")}
 if call(b.token,"http://127.0.0.1:8765",body)!=200{t.Fatal("Gravação falhou")}
}
