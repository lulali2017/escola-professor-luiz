//go:build linux
package main
import (
 "context"
 "os/exec"
 "strings"
 "time"
 "os"
)
// Preliminary consent only; caller must use a trusted desktop session.
func ConfirmGuestDialogLinux(r GuestNativeRequest)bool{
 args,e:=NativeGuestArguments(r);if e!=nil{return false}
 message:="Operação solicitada:\n"+strings.Join(args," ")+"\nUse somente disco virtual dedicado. A instalação pode apagar seu conteúdo. Continuar para a verificação de segurança?"
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 path:="/usr/bin/zenity"
 if st,e:=os.Stat(path);e!=nil||!st.Mode().IsRegular(){return false}
 return exec.CommandContext(ctx,path,"--question","--title=RENASCE — Confirmar operação","--text="+message,"--default-cancel","--ok-label=Sim","--cancel-label=Não").Run()==nil
}
