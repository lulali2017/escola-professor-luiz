//go:build linux
package main

// ConfirmGuestDialog requests preliminary consent in the trusted native desktop.
// A positive result is not component authentication or permission to execute.
func ConfirmGuestDialog(r GuestNativeRequest) bool {
 if _,err:=NativeGuestArguments(r);err!=nil{return false}
 return ConfirmGuestDialogLinux(r)
}
