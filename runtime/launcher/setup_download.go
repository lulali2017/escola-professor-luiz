package main
import("context";"crypto/sha256";"encoding/hex";"fmt";"io";"net/http";"net/url";"os";"path/filepath";"time")

// DownloadSetupPackage downloads into a trusted private directory.
// Expected size and digest must come from trusted release metadata.
// Returns a verified temporary file; caller owns cleanup and publication.
func DownloadSetupPackage(ctx context.Context, source,dir,digest string,size int64,progress func(int64,int64))(string,error){
 u,e:=url.Parse(source)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil{return "",fmt.Errorf("URL HTTPS inválida")}
 expected,e:=hex.DecodeString(digest)
 if e!=nil||len(expected)!=32||size<=0||size>32<<30{return "",fmt.Errorf("metadados inválidos")}
 if !filepath.IsAbs(dir){return "",fmt.Errorf("destino absoluto obrigatório")}
 client:=&http.Client{Timeout:2*time.Hour,CheckRedirect:func(r *http.Request,via []*http.Request)error{
  if len(via)>=5||r.URL.Scheme!="https"||r.URL.User!=nil{return fmt.Errorf("redirecionamento recusado")};return nil
 }}
 req,e:=http.NewRequestWithContext(ctx,"GET",source,nil);if e!=nil{return "",e}
 req.Header.Set("Accept-Encoding","identity")
 resp,e:=client.Do(req);if e!=nil{return "",e};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.ContentLength>=0&&resp.ContentLength!=size{return "",fmt.Errorf("resposta incompatível")}
 f,e:=os.CreateTemp(dir,"renasce-download-*.part");if e!=nil{return "",e}
 name:=f.Name();success:=false
 defer func(){f.Close();if !success{os.Remove(name)}}()
 hash:=sha256.New();w:=io.MultiWriter(f,hash)
 buf:=make([]byte,64*1024);var n int64
 for{
  k,err:=resp.Body.Read(buf)
  if k>0{if int64(k)>size-n{return "",fmt.Errorf("tamanho excedido")};if _,e=w.Write(buf[:k]);e!=nil{return "",e};n+=int64(k);if progress!=nil{progress(n,size)}}
  if err==io.EOF{break};if err!=nil{return "",err}
 }
 if n!=size||hex.EncodeToString(hash.Sum(nil))!=hex.EncodeToString(expected){return "",fmt.Errorf("integridade inválida")}
 if e=f.Sync();e!=nil{return "",e};if e=f.Close();e!=nil{return "",e}
 success=true;return name,nil
}
