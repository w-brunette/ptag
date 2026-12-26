package web
import ("testing";"strings";"os";"github.com/w-brunette/ptag/src/internal/web/views";"github.com/w-brunette/ptag/src/tags")
func TestTempPreview(t *testing.T){
s:=views.Session{SignedIn:true,ProtectionActive:true,DisplayName:"Ana"}
a:=views.Dashboard{Subscription:views.Subscription{Session:s,Plan:tags.Plan{Active:true}},Items:[]tags.Item{{Model:"pet",Description:"Megui",PublicID:"12345678",Revision:1,LostMode:true},{Model:"produto",Description:"Furadeira",PublicID:"22345678",Borrower:"Ana",Overdue:true,DaysLate:2,Revision:1},{Model:"outro",Description:"Bolsa",PublicID:"32345678",Paused:true}}}
for name,data:=range map[string]any{"customer/dashboard":a,"tags/list":views.TagList{Session:s,Items:a.Items,Plan:a.Plan},"customer/inbox":views.Inbox{Messages:[]tags.Message{{Model:"pet",PublicID:"12345678",Body:"Encontrei a Megui",Description:"Megui"}}}}{
var b strings.Builder
if err:=pages.execute(&b,name,data,s);err!=nil{t.Fatal(err)}
os.WriteFile("/private/tmp/ptagcheck.Z42kPI/"+strings.Split(name,"/")[1]+".html",[]byte(b.String()),0600)
}}
