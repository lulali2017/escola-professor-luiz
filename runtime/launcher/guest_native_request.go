package main
import (
 "fmt"
 "strconv"
)
type GuestNativeRequest struct{
 Action string
 Base string
 Profile string
 RAMMiB int
 CPUs int
}
// NativeGuestArguments only constructs fixed arguments. It does not authorize or execute.
func NativeGuestArguments(r GuestNativeRequest)([]string,error){
 if r.Base!="debian"&&r.Base!="alpine"{return nil,fmt.Errorf("base inválida")}
 switch r.Action{
 case "create-disk":
 if r.Profile!=""||r.RAMMiB!=0||r.CPUs!=0{return nil,fmt.Errorf("parâmetros inesperados")}
 return []string{"--create-disk",r.Base},nil
 case "install-guest","start-guest":
 switch r.Profile{case "auto","lite","full","plus":default:return nil,fmt.Errorf("perfil inválido")}
 if r.RAMMiB<512||r.RAMMiB>1048576||r.RAMMiB%128!=0||r.CPUs<1||r.CPUs>256{return nil,fmt.Errorf("recursos inválidos")}
 return []string{"--"+r.Action,r.Base,r.Profile,strconv.Itoa(r.RAMMiB),strconv.Itoa(r.CPUs)},nil
 default:return nil,fmt.Errorf("operação inválida")
 }
}
