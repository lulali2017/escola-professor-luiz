//go:build windows

package main

import (
 "strings"
 "syscall"
 "unsafe"
)

// ConfirmGuestDialogWindows is preliminary consent only.
// It must be called from a trusted native session; it does not authenticate components.
func ConfirmGuestDialogWindows(r GuestNativeRequest)bool{
 args,e:=NativeGuestArguments(r);if e!=nil{return false}
 title,e:=syscall.UTF16PtrFromString("RENASCE — Confirmar operação");if e!=nil{return false}
 message,e:=syscall.UTF16PtrFromString("Operação solicitada:\n"+strings.Join(args," ")+"\n\nUse somente um disco virtual dedicado. A instalação pode apagar seu conteúdo.\nDeseja continuar para a verificação de segurança?");if e!=nil{return false}
 dll:=syscall.NewLazyDLL("user32.dll")
 proc:=dll.NewProc("MessageBoxW")
 if e:=proc.Find();e!=nil{return false}
 // MB_YESNO | MB_ICONWARNING | MB_DEFBUTTON2
 result,_,_:=proc.Call(0,uintptr(unsafe.Pointer(message)),uintptr(unsafe.Pointer(title)),0x134)
 return result==6
}
