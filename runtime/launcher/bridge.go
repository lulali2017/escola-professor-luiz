package main
import ("net/http";"encoding/json";"crypto/rand";"encoding/hex";"crypto/subtle";"io";"strings")
type Bridge struct{ Storage PortableStorage; token string }
func NewBridge(s PortableStorage)(*Bridge,error){b:=make([]byte,32);if _,e:=rand.Read(b);e!=nil{return nil,e};return &Bridge{Storage:s,token:hex.EncodeToString(b)},nil}
func(b *Bridge) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if r.Host!="127.0.0.1:8765"||r.Header.Get("Origin")!="http://127.0.0.1:8765"||subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Renasce-Token")),[]byte(b.token))!=1{http.Error(w,"Acesso negado",403);return}
 if r.Method!="POST"{http.Error(w,"Método inválido",405);return}
 if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){http.Error(w,"Formato inválido",415);return}
 var q struct{Action string;Key string;Data json.RawMessage}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxStorageBytes+4096));if e!=nil||json.Unmarshal(raw,&q)!=nil{http.Error(w,"Pedido inválido",400);return}
 w.Header().Set("Content-Type","application/json")
 switch q.Action{
 case "read": data,e:=b.Storage.Read("escola-musica",q.Key);if e!=nil||!json.Valid(data){http.Error(w,"Dados indisponíveis",404);return};w.Write(data)
 case "write":if !json.Valid(q.Data){http.Error(w,"Dados inválidos",400);return};if e:=b.Storage.Write("escola-musica",q.Key,q.Data);e!=nil{http.Error(w,"Falha de gravação",500);return};w.Write([]byte("{\"ok\":true}"))
 default:http.Error(w,"Operação não permitida",400)
 }
}
