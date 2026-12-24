package main
import (
 "bufio"
 "fmt"
 "io"
 "strings"
)
// ConfirmNativeGuestRequest requires a trusted native console, never browser input.
// This is a preliminary authorization; authenticated operations retain their own checks.
func ConfirmNativeGuestRequest(r GuestNativeRequest,in *bufio.Reader,out io.Writer)bool{
 args,e:=NativeGuestArguments(r);if e!=nil||in==nil||out==nil{return false}
 phrase:="AUTORIZAR "+strings.Join(args," ")
 if _,e=fmt.Fprintf(out,"Solicitação de máquina virtual: %s\nUse apenas disco virtual dedicado e componentes confiáveis.\nDigite exatamente %s para continuar:\n",strings.Join(args," "),phrase);e!=nil{return false}
 line,e:=in.ReadSlice('\n');if e!=nil{return false}
 return strings.TrimSuffix(strings.TrimSuffix(string(line),"\n"),"\r")==phrase
}
