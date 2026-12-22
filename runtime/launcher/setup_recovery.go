package main

import("encoding/json";"fmt";"os";"path/filepath";"io";"sync")

type SetupActivation struct {
 Active string `json:"active"`
 Previous string `json:"previous"`
}
var activationMu sync.Mutex

// SwitchSetupVersion changes only the version pointer, not personal data.
// root must be private; verified versions must already exist in versions/.
// Caller must stop running applications and serialize across processes.
func SwitchSetupVersion(root,target string,confirmed bool)(SetupActivation,error){
 activationMu.Lock();defer activationMu.Unlock()
 var state SetupActivation
 if !confirmed||!filepath.IsAbs(root)||!rnaVersion.MatchString(target){return state,fmt.Errorf("ativação não autorizada ou inválida")}
 check:=func(v string)error{
  if !rnaVersion.MatchString(v){return fmt.Errorf("versão inválida")}
  for _,p:=range []string{filepath.Join(root,"versions"),filepath.Join(root,"versions",v)}{
   s,e:=os.Lstat(p);if e!=nil{return e};if !s.IsDir()||s.Mode()&os.ModeSymlink!=0{return fmt.Errorf("pasta inválida")}
  };return nil
 }
 if e:=check(target);e!=nil{return state,e}
 path:=filepath.Join(root,"activation.json")
 f,e:=os.Open(path)
 if e==nil{
  b,err:=io.ReadAll(io.LimitReader(f,4097));f.Close()
  if err!=nil||len(b)>4096||json.Unmarshal(b,&state)!=nil{return SetupActivation{},fmt.Errorf("registro inválido")}
  if err=check(state.Active);err!=nil{return state,err}
  if state.Previous!=""{if err=check(state.Previous);err!=nil{return state,err}}
 }else if !os.IsNotExist(e){return state,e}
 if state.Active==target{return state,nil}
 next:=SetupActivation{Active:target,Previous:state.Active}
 tmp,e:=os.CreateTemp(root,"activation-*.tmp");if e!=nil{return state,e}
 defer os.Remove(tmp.Name());defer tmp.Close()
 if e=json.NewEncoder(tmp).Encode(next);e!=nil{return state,e}
 if e=tmp.Sync();e!=nil{return state,e};if e=tmp.Close();e!=nil{return state,e}
 if e=os.Rename(tmp.Name(),path);e!=nil{return state,e}
 return next,nil
}
