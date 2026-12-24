package main

import (
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestGuestActionGuard(t *testing.T){
 var g GuestActionGuard
 if _,e:=g.Issue("create-disk","debian",false);e==nil{t.Fatal("consent required")}
 if _,e:=g.Issue("arbitrary","debian",true);e==nil{t.Fatal("invalid action accepted")}
 if _,e:=g.Issue("create-disk","invalid",true);e==nil{t.Fatal("invalid base accepted")}
 token,e:=g.Issue("create-disk","debian",true);if e!=nil{t.Fatal(e)}
 if len(token)!=64{t.Fatal("invalid token length")}
 if g.Consume("wrong","create-disk","debian")||g.Consume(token,"start-guest","debian")||g.Consume(token,"create-disk","alpine"){t.Fatal("authorization binding failed")}
 var wg sync.WaitGroup
 var successes atomic.Int32
 for i:=0;i<16;i++{wg.Add(1);go func(){defer wg.Done();if g.Consume(token,"create-disk","debian"){successes.Add(1)}}()}
 wg.Wait()
 if successes.Load()!=1{t.Fatal("token must be consumed exactly once")}
 if g.Consume(token,"create-disk","debian"){t.Fatal("replay accepted")}
 old,e:=g.Issue("start-guest","alpine",true);if e!=nil{t.Fatal(e)}
 next,e:=g.Issue("start-guest","alpine",true);if e!=nil{t.Fatal(e)}
 if old==next||g.Consume(old,"start-guest","alpine"){t.Fatal("old authorization remained valid")}
 g.mu.Lock();g.expires=time.Now().Add(-time.Second);g.mu.Unlock()
 if g.Consume(next,"start-guest","alpine"){t.Fatal("expired authorization accepted")}
}
