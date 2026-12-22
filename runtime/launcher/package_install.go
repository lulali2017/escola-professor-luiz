package main
import("fmt";"os";"path/filepath";"sync")
var installMu sync.Mutex

// InstallRNA stores immutable package versions separately from user data.
// root must be private, trusted, and outside the HTTP document root.
// Only one runtime process may modify this root.
func InstallRNA(root string,data []byte,allowChange bool)(string,error){
 installMu.Lock();defer installMu.Unlock()
 if len(data)>64<<20{return "",fmt.Errorf("pacote excede limite")}
 if e:=os.MkdirAll(root,0700);e!=nil{return "",e}
 info,stage,e:=StageRNA(root,data);if e!=nil{return "",e}
 defer os.RemoveAll(stage)
 items,e:=LoadRegistry(root);if e!=nil{return "",e}
 decision,e:=PlanRNAImport(items,info);if e!=nil{return "",e}
 switch decision{
 case "duplicate":return decision,nil
 case "conflict":return decision,fmt.Errorf("conflito de versão")
 case "upgrade","downgrade":if !allowChange{return decision,fmt.Errorf("confirmação necessária")}
 }
 parent:=filepath.Join(root,"packages",info.ID)
 if e=os.MkdirAll(parent,0700);e!=nil{return "",e}
 dest:=filepath.Join(parent,info.SHA256)
 if _,e=os.Lstat(dest);!os.IsNotExist(e){return "",fmt.Errorf("destino existente ou inacessível")}
 if e=os.Rename(stage,dest);e!=nil{return "",e}
 found:=false
 for i:=range items{if items[i].ID==info.ID{items[i]=info;found=true;break}}
 if !found{items=append(items,info)}
 if e=SaveRegistry(root,items);e!=nil{
 // Preserve orphaned package for manual recovery; never delete prior version.
 return "",fmt.Errorf("pacote preparado, catálogo não atualizado: %w",e)
 }
 return decision,nil
}
