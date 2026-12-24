package main

import (
 "bufio"
 "fmt"
 "net"
 "net/http"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "runtime"
 "strings"
 "time"
 "context"
 "encoding/json"
 "strconv"
)

func main() {
 exe, err := os.Executable()
 if err != nil { panic(err) }
 base := filepath.Dir(exe)
 root := base
 for i:=0;i<5;i++ {
  if _,e:=os.Stat(filepath.Join(root,"runtime","index.html"));e==nil {break}
  root=filepath.Dir(root)
 }
 if _,e:=os.Stat(filepath.Join(root,"runtime","index.html"));e!=nil {fmt.Println("Pasta RENASCE não encontrada.");return}
 // Explicit console-only commands; no web route or automatic execution.
 if len(os.Args)>1 {
  action:=strings.TrimPrefix(os.Args[1],"--")
  if len(os.Args)<3||os.Args[1]!="--"+action {fmt.Fprintln(os.Stderr,"Comando inválido");os.Exit(2)}
  profile:="auto";ram,cpus:=0,0
  switch action{
  case "create-disk":
   if len(os.Args)!=3{fmt.Fprintln(os.Stderr,"Uso: --create-disk debian|alpine");os.Exit(2)}
  case "install-guest","start-guest":
   if len(os.Args)!=6{fmt.Fprintln(os.Stderr,"Uso: --"+action+" debian|alpine perfil RAM-MiB CPUs");os.Exit(2)}
   profile=os.Args[3]
   var e1,e2 error
   ram,e1=strconv.Atoi(os.Args[4]);cpus,e2=strconv.Atoi(os.Args[5])
   if e1!=nil||e2!=nil||ram<512||ram%128!=0||cpus<1{fmt.Fprintln(os.Stderr,"RAM ou CPU inválida");os.Exit(2)}
  default:fmt.Fprintln(os.Stderr,"Comando inválido");os.Exit(2)
  }
  ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt)
  defer cancel()
  if e:=RunTrustedGuestOperation(ctx,root,action,os.Args[2],profile,ram,cpus,bufio.NewReader(os.Stdin),os.Stdout);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
  return
 }
 listener,err:=net.Listen("tcp","127.0.0.1:8765")
 if err!=nil {fmt.Println("Porta 8765 ocupada. Encerre a outra sessão RENASCE.",err);return}
 allowed:=map[string]bool{".md":true,".html":true,".js":true,".css":true,".json":true,".png":true,".jpg":true,".jpeg":true,".webp":true,".svg":true,".ico":true,".woff":true,".woff2":true,".mp3":true,".wav":true,".ogg":true,".pdf":true,".xml":true,".musicxml":true,".mid":true,".txt":true,".webmanifest":true,".gif":true,".m4a":true}

 engine:=filepath.Join(root,"runtime","engine",runtime.GOOS+"-"+runtime.GOARCH,"renasce-engine")
 if runtime.GOOS=="windows" {engine+=".exe"}
 engineInfo,engineErr:=os.Lstat(engine)
 if engineErr==nil && !engineInfo.Mode().IsRegular(){engineErr=fmt.Errorf("motor inválido")}
 if engineErr==nil && runtime.GOOS!="windows" && engineInfo.Mode().Perm()&0111==0 {engineErr=fmt.Errorf("motor sem permissão de execução")}
 srv:=&http.Server{ReadHeaderTimeout:5*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:32<<10,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.Host!="127.0.0.1:8765" {http.Error(w,"Host inválido",403);return}
 if r.Method!="GET"&&r.Method!="HEAD" {http.Error(w,"Método inválido",405);return}
 for _,p:=range strings.Split(r.URL.Path,"/"){if strings.HasPrefix(p,".") {http.NotFound(w,r);return}}
 if r.URL.Path=="/runtime/resources.json" {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  report,e:=ReadResourceReport(root)
  if e!=nil {w.WriteHeader(503);json.NewEncoder(w).Encode(map[string]string{"error":"Medição indisponível"});return}
  json.NewEncoder(w).Encode(report);return
 }
 if r.URL.Path=="/runtime/guest-capabilities.json" {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  _,_,keyErr:=productionComponentKeys()
  reason:="Autorização nativa ainda não integrada"
  if keyErr!=nil{reason=keyErr.Error()}
  json.NewEncoder(w).Encode(map[string]interface{}{"version":1,"os":runtime.GOOS,"arch":runtime.GOARCH,"inventory":true,"productionKeysAvailable":keyErr==nil,"createDisk":false,"installGuest":false,"startGuest":false,"importISO":false,"importQEMU":false,"reason":reason})
  return
 }
 if r.URL.Path=="/runtime/guest-inventory.json" {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  base:=r.URL.Query().Get("base")
  if base!="debian"&&base!="alpine"{w.WriteHeader(400);json.NewEncoder(w).Encode(map[string]string{"error":"Base inválida"});return}
  inventory,e:=InspectGuestInventory(root,base)
  if e!=nil{w.WriteHeader(503);json.NewEncoder(w).Encode(map[string]string{"error":"Inventário indisponível"});return}
  json.NewEncoder(w).Encode(inventory);return
 }
 if r.URL.Path=="/runtime/setup-plan.json" {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  host,err:=DetectSetupHost(root)
  if err!=nil {w.WriteHeader(503);json.NewEncoder(w).Encode(map[string]string{"error":"Diagnóstico indisponível"});return}
  q:=r.URL.Query()
  plan,err:=PlanSetup(host,q.Get("profile"))
  if err==nil&&(q.Has("ramMiB")||q.Has("cpus")){
   ram,e1:=strconv.Atoi(q.Get("ramMiB"))
   cpus,e2:=strconv.Atoi(q.Get("cpus"))
   if e1!=nil||e2!=nil{err=fmt.Errorf("Informe RAM e CPU inteiras")}else{plan,err=CustomizeSetup(host,q.Get("profile"),ram,cpus)}
  }
  if err!=nil {w.WriteHeader(422);json.NewEncoder(w).Encode(map[string]string{"error":err.Error()});return}
  json.NewEncoder(w).Encode(plan)
  return
 }
 if r.URL.Path=="/runtime/diagnostic.json" {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  host,err:=DetectSetupHost(root)
  if err!=nil {w.WriteHeader(503);json.NewEncoder(w).Encode(map[string]string{"error":"Diagnóstico indisponível"});return}
  json.NewEncoder(w).Encode(map[string]interface{}{"os":host.OS,"arch":host.Arch,"ramMiB":host.RAMMiB,"availableMiB":host.AvailableMiB,"cores":host.Cores,"freeDiskMiB":host.FreeDiskMiB})
  return
 }
 if r.URL.Path=="/runtime/host.json" {w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");json.NewEncoder(w).Encode(map[string]interface{}{"os":runtime.GOOS,"arch":runtime.GOARCH,"cores":runtime.NumCPU(),"embeddedEngineAvailable":engineErr==nil});return}
 if r.URL.Path=="/runtime/"||r.URL.Path=="/renasce/"||r.URL.Path=="/jogo-notas/" {r.URL.Path+="index.html"}
 if !strings.HasPrefix(r.URL.Path,"/runtime/")&&!strings.HasPrefix(r.URL.Path,"/renasce/")&&r.URL.Path!="/jogo-notas/index.html"&&r.URL.Path!="/assets/predio/parede-violoes.png"&&strings.Count(r.URL.Path,"/")>1 {http.NotFound(w,r);return}
 if strings.HasSuffix(strings.ToLower(r.URL.Path),".md") && r.URL.Path!="/LEIA-ME.md" && r.URL.Path!="/NATIVE-INSTALL.md" && r.URL.Path!="/runtime/sdk/MANUAL-CODIGO.md" && r.URL.Path!="/runtime/sdk/MANUAL-VISUAL.md" {http.NotFound(w,r);return}
 if !allowed[strings.ToLower(filepath.Ext(r.URL.Path))] {http.NotFound(w,r);return}
 if strings.HasPrefix(r.URL.Path,"/runtime/") && r.URL.Path!="/runtime/index.html" && r.URL.Path!="/runtime/manifest.json" && r.URL.Path!="/runtime/projects.json" && !strings.HasPrefix(r.URL.Path,"/runtime/sdk/") {http.NotFound(w,r);return}
 // Refuse symlinks and non-regular static files, including intermediate paths.
 current:=root
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/"),"/")
 for i,part:=range parts{
  if part==""||strings.ContainsAny(part,"\\\\:"){http.NotFound(w,r);return}
  current=filepath.Join(current,part)
  st,e:=os.Lstat(current)
  if e!=nil||st.Mode()&os.ModeSymlink!=0||(i<len(parts)-1&&!st.IsDir())||(i==len(parts)-1&&!st.Mode().IsRegular()){http.NotFound(w,r);return}
 }
 w.Header().Set("X-Content-Type-Options","nosniff")
 f,e:=os.Open(current);if e!=nil{http.NotFound(w,r);return};defer f.Close()
 st,e:=f.Stat();if e!=nil||!st.Mode().IsRegular(){http.NotFound(w,r);return}
 http.ServeContent(w,r,st.Name(),st.ModTime(),f)
 })}
 go func(){if e:=srv.Serve(listener);e!=nil&&e!=http.ErrServerClosed{fmt.Println(e)}}()
 url:="http://127.0.0.1:8765/runtime/index.html"
 var cmd *exec.Cmd
 if engineErr==nil {cmd=exec.Command(engine,url)} else {switch runtime.GOOS {case "windows":cmd=exec.Command("rundll32","url.dll,FileProtocolHandler",url);case "darwin":cmd=exec.Command("open",url);default:cmd=exec.Command("xdg-open",url)}}
 if err:=cmd.Start();err!=nil && engineErr==nil {fmt.Println("Motor próprio indisponível; tentando navegador do sistema:",err);switch runtime.GOOS {case "windows":cmd=exec.Command("rundll32","url.dll,FileProtocolHandler",url);case "darwin":cmd=exec.Command("open",url);default:cmd=exec.Command("xdg-open",url)};if e:=cmd.Start();e!=nil{fmt.Println("Abra manualmente:",url,e)}else{go func(){if e:=cmd.Wait();e!=nil{fmt.Println("Visualizador encerrado com erro:",e)}}()}}else if err!=nil{fmt.Println("Não foi possível abrir o visualizador. Abra manualmente:",url,err)}else{go func(){if e:=cmd.Wait();e!=nil{fmt.Println("Visualizador encerrado com erro:",e,"Abra manualmente:",url)}}()}
 fmt.Println("RENASCE:",url,"|",runtime.GOOS,runtime.GOARCH)
 fmt.Println("Pressione Enter ou Ctrl+C para encerrar.")
 stop:=make(chan os.Signal,1);signal.Notify(stop,os.Interrupt)
 done:=make(chan struct{});go func(){fmt.Scanln();close(done)}()
 select{case <-stop:case <-done:}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();srv.Shutdown(ctx)
}
