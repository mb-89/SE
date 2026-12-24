package main
import ("fmt";"go/ast";"go/parser";"go/token";"go/types";"io/fs";"os";"path/filepath";"regexp";"strconv";"strings")
var typed=regexp.MustCompile("(?:^|[\\s(`'\"/])(?:git|gh|se|cd|node|RUNME|RUNME\\.cmd|apt|winget|claude|copilot|uv|sudo|rm|npm|go|kill|systemctl) (?:[^A-Z]|$)")
func lit(x ast.Expr)(string,bool){l,ok:=x.(*ast.BasicLit);if !ok||l.Kind!=token.STRING{return "",false};s,_:=strconv.Unquote(l.Value);return s,true}
func main(){
 root:=os.Args[1]
 filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
  if e!=nil||d.IsDir()||!strings.HasSuffix(p,".go")||strings.HasSuffix(p,"_test.go")||strings.Contains(p,"testkit"){return nil}
  fset:=token.NewFileSet(); f,err:=parser.ParseFile(fset,p,nil,0); if err!=nil{return nil}
  inside:=map[ast.Node]bool{}
  ast.Inspect(f,func(n ast.Node)bool{
   switch n:=n.(type){
   case *ast.BinaryExpr:
    if n.Op!=token.ADD||inside[n]{return true}
    var parts []ast.Expr; var flat func(ast.Expr); flat=func(x ast.Expr){if b,ok:=x.(*ast.BinaryExpr);ok&&b.Op==token.ADD{inside[b]=true;flat(b.X);flat(b.Y);return};parts=append(parts,x)}; flat(n)
    in:=false; var bad []string
    for _,x:=range parts{ if s,ok:=lit(x);ok{ if typed.MatchString(s){in=true}} else if in { t:=types.ExprString(x); if !strings.HasPrefix(t,"sio.")&&!strings.Contains(t,"Error()"){bad=append(bad,t)}}}
    if bad!=nil{fmt.Println(fset.Position(n.Pos()),"ADD",bad)}
   case *ast.CallExpr:
    fn:=types.ExprString(n.Fun)
    for i,a:=range n.Args{ s,ok:=lit(a); if ok&&strings.Contains(s,"%")&&i+1<len(n.Args){ at:=typed.FindStringIndex(s); if at!=nil&&strings.Contains(s[at[0]:],"%"){ var r []string; for _,b:=range n.Args[i+1:]{r=append(r,types.ExprString(b))}; fmt.Println(fset.Position(n.Pos()),"FMT",fn,s,r)}}
     }
   }
   return true})
  return nil})
}
