package main
import (
 "context"
 "fmt"
 "sync"
)
type GuestOperationStatus struct{
 State string
 Action string
 Base string
}
type GuestOperationManager struct{
 mu sync.Mutex
 status GuestOperationStatus
 cancel context.CancelFunc
}
// Status returns a snapshot without exposing paths or credentials.
func(m *GuestOperationManager)Status()GuestOperationStatus{
 m.mu.Lock();defer m.mu.Unlock()
 s:=m.status;if s.State==""{s.State="idle"};return s
}
// Run serializes operations within one launcher process.
// execute must perform independent native consent and authentication.
// No browser route is authorized by this manager.
func(m *GuestOperationManager)Run(ctx context.Context,r GuestNativeRequest,execute func(context.Context,GuestNativeRequest)error)error{
 if _,e:=NativeGuestArguments(r);e!=nil{return e}
 if execute==nil{return fmt.Errorf("executor indisponível")}
 if e:=ctx.Err();e!=nil{return e}
 m.mu.Lock()
 if m.status.State=="running"{m.mu.Unlock();return fmt.Errorf("outra operação está em andamento")}
 ctx,cancel:=context.WithCancel(ctx)
 m.cancel=cancel
 m.status=GuestOperationStatus{"running",r.Action,r.Base};m.mu.Unlock()
 state:="failed"
 defer func(){cancel();m.mu.Lock();m.status.State=state;m.cancel=nil;m.mu.Unlock()}()
 if e:=ctx.Err();e!=nil{state="cancelled";return e}
 if e:=execute(ctx,r);e!=nil{if ctx.Err()!=nil{state="cancelled"};return e}
 state="completed";return nil
}

// Cancel requests cancellation; completion is reported only when executor returns.
func(m *GuestOperationManager)Cancel()bool{
 m.mu.Lock();defer m.mu.Unlock()
 if m.status.State!="running"||m.cancel==nil{return false}
 m.cancel();return true
}
