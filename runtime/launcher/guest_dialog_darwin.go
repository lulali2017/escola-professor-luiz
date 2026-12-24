//go:build darwin
package main
import (
 "context"
 "os/exec"
 "strings"
 "time"
 
)
// Preliminary consent only; caller must use a trusted desktop session.
func ConfirmGuestDialogDarwin(r GuestNativeRequest)bool{
 args,e:=NativeGuestArguments(r);if e!=nil{return false}
 message:="Operação solicitada:\n"+strings.Join(args," ")+"\nUse somente disco virtual dedicado. A instalação pode apagar seu conteúdo. Continuar para a verificação de segurança?"
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 script:="on run argv\n display dialog (item 1 of argv) with title \"RENASCE — Confirmar operação\" buttons {\"Não\", \"Sim\"} default button \"Não\" cancel button \"Não\" with icon caution\nend run"
 return exec.CommandContext(ctx,"/usr/bin/osascript","-e",script,message).Run()==nil
}
