package web
import("testing";"strings";"os";"github.com/w-brunette/ptag/src/internal/tags";"github.com/w-brunette/ptag/src/internal/admin")
func TestWorkspacePreview(t *testing.T){
items:=[]tags.Item{
 {PublicID:"12345678",Model:"produto",Description:"Furadeira de impacto",Revision:2,LoansEnabled:true,Borrower:"Ana Silva",Overdue:true},
 {PublicID:"87654321",Model:"outro",Description:"Mala de viagem azul",Revision:1},
 {PublicID:"98765432",Model:"pet",Description:"Megui",Revision:2},
 {PublicID:"23456789",Model:"produto",Paused:true},
}
for name,v:=range map[string]view{"account":{Account:accountView{Screen:"list",Items:items,Admin:true}},"overview":{Admin:&adminPage{Screen:"overview",Metrics:admin.Metrics{Customers:127,Personal:28,Free:99,Tags:427,Reads:907,Expiring:3,ReportedPix:2,OpenPix:7,Revenue:125090,Payers:23}}}}{
 var b strings.Builder
 if err:=page.ExecuteTemplate(&b,"page.html",v);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile("/private/tmp/ptag-review.teISkZLm/"+name+".html",[]byte(strings.ReplaceAll(b.String(),"/static/","static/")),0600);err!=nil{t.Fatal(err)}
}
}
