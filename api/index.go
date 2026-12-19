package handler

import (
  "context"
  "database/sql"
  "encoding/csv"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "os"
  "sort"
  "strconv"
  "strings"
  "sync"
  "time"

  _ "github.com/jackc/pgx/v5/stdlib"
  "example.com/permitgraph/graph"
)

const workspaceID = "default"

type reviewState struct {
  Snapshot graph.Snapshot `json:"snapshot"`
  At string `json:"at"`
  MFA bool `json:"mfa"`
  Source string `json:"source"`
  Version int `json:"version"`
  History []map[string]any `json:"history"`
}

type workspaceStore struct {
  mu sync.Mutex
  db *sql.DB
  once sync.Once
  initErr error
}
var store workspaceStore

func dsn() string {
  for _, key := range []string{"POSTGRES_URL","POSTGRES_URL_NON_POOLING","DATABASE_URL","PRISMA_DATABASE_URL"} {
    if value := strings.TrimSpace(os.Getenv(key)); value != "" { return value }
  }
  return ""
}
func (s *workspaceStore) database(ctx context.Context) error {
  s.once.Do(func() {
    value := dsn()
    if value == "" { s.initErr = errors.New("database connection is not configured"); return }
    s.db, s.initErr = sql.Open("pgx", value)
    if s.initErr != nil { return }
    s.db.SetMaxOpenConns(3)
    s.db.SetMaxIdleConns(1)
    s.db.SetConnMaxLifetime(5*time.Minute)
    s.initErr = s.db.PingContext(ctx)
    if s.initErr != nil { _ = s.db.Close(); return }
    _, s.initErr = s.db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS permitgraph_workspace (workspace_id text PRIMARY KEY, state jsonb NOT NULL, updated_at timestamptz NOT NULL DEFAULT now())")
  })
  return s.initErr
}

func defaultState() reviewState {
  return reviewState{
    Snapshot: graph.Snapshot{
      Version: 1, Name: "Synthetic settlement platform",
      Nodes: []graph.Node{
        {ID:"supplier",Kind:"identity",Label:"Supplier"}, {ID:"settlement-worker",Kind:"identity",Label:"Settlement Worker"}, {ID:"vendor-api",Kind:"identity",Label:"Vendor Api"},
        {ID:"export-role",Kind:"role",Label:"Export Role"}, {ID:"operations-role",Kind:"role",Label:"Operations Role"}, {ID:"customer-records",Kind:"resource",Label:"Customer Records"}, {ID:"payment-ledger",Kind:"resource",Label:"Payment Ledger"},
      },
      Edges: []graph.Edge{
        {ID:"supplier-legacy-trust",From:"supplier",To:"export-role",Action:"assume",Effect:"allow",Removable:true,Cost:2},
        {ID:"supplier-alternate-trust",From:"supplier",To:"operations-role",Action:"assume",Effect:"allow",Removable:true,Cost:3},
        {ID:"settlement-business-trust",From:"settlement-worker",To:"operations-role",Action:"assume",Effect:"allow",Removable:true,Cost:1},
        {ID:"operations-export-trust",From:"operations-role",To:"export-role",Action:"assume",Effect:"allow",Removable:true,Cost:1},
        {ID:"records-read",From:"export-role",To:"customer-records",Action:"read",Effect:"allow",Removable:true,Cost:1},
        {ID:"ledger-read",From:"operations-role",To:"payment-ledger",Action:"read",Effect:"allow",Removable:true,Cost:1},
        {ID:"vendor-mfa-gated",From:"vendor-api",To:"customer-records",Action:"read",Effect:"allow",Removable:true,Cost:1,RequiresMFA:true},
        {ID:"supplier-ledger-allow",From:"supplier",To:"payment-ledger",Action:"read",Effect:"allow",Removable:true,Cost:1},
        {ID:"supplier-ledger-deny",From:"supplier",To:"payment-ledger",Action:"read",Effect:"deny",Removable:false,Cost:0},
      },
      Forbidden: []graph.Request{
        {Principal:"supplier",Resource:"customer-records",Action:"read"}, {Principal:"supplier",Resource:"payment-ledger",Action:"read"}, {Principal:"vendor-api",Resource:"customer-records",Action:"read"},
      },
      Required: []graph.Request{
        {Principal:"settlement-worker",Resource:"customer-records",Action:"read"}, {Principal:"settlement-worker",Resource:"payment-ledger",Action:"read"},
      },
    },
    At:"2026-11-10T10:00:00Z", Source:"Sample snapshot", Version:1, History:[]map[string]any{},
  }
}
func (s *workspaceStore) load(ctx context.Context) (reviewState,error) {
  if err:=s.database(ctx); err!=nil{return reviewState{},err}
  var data []byte
  err:=s.db.QueryRowContext(ctx,"SELECT state FROM permitgraph_workspace WHERE workspace_id = $1",workspaceID).Scan(&data)
  if errors.Is(err,sql.ErrNoRows){ state:=defaultState(); if err:=s.save(ctx,state);err!=nil{return reviewState{},err}; return state,nil }
  if err!=nil{return reviewState{},err}
  var state reviewState
  if err:=json.Unmarshal(data,&state);err!=nil{return reviewState{},err}
  if err:=graph.Validate(state.Snapshot);err!=nil{return reviewState{},err}
  return state,nil
}
func (s *workspaceStore) save(ctx context.Context,state reviewState) error {
  data,err:=json.Marshal(state);if err!=nil{return err}
  _,err=s.db.ExecContext(ctx,"INSERT INTO permitgraph_workspace(workspace_id,state,updated_at) VALUES($1,$2::jsonb,now()) ON CONFLICT(workspace_id) DO UPDATE SET state=EXCLUDED.state,updated_at=now()",workspaceID,string(data))
  return err
}
func contextFor(at string,mfa bool)(graph.Context,error){t,err:=time.Parse(time.RFC3339,at);return graph.Context{At:t,MFA:mfa},err}
func report(s reviewState,budget int)map[string]any{
  ctx,_:=contextFor(s.At,s.MFA); analysis,err:=graph.Analyze(s.Snapshot,ctx,nil)
  result:=map[string]any{"snapshot":s.Snapshot,"at":s.At,"mfa":s.MFA,"source":s.Source,"version":s.Version,"history":s.History,"analysis":analysis,"plan":nil}
  if err!=nil{result["plan_error"]=err.Error();return result}
  plan,err:=graph.PlanRemediation(s.Snapshot,ctx,budget);if err!=nil{result["plan_error"]=err.Error()}else{result["plan"]=plan};return result
}
func jsonResponse(w http.ResponseWriter,status int,value any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(value)}
func sameOrigin(r *http.Request)bool{origin:=r.Header.Get("Origin");if origin==""{return true};u,err:=url.Parse(origin);return err==nil&&u.Host==r.Host&&(u.Scheme=="https"||u.Scheme=="http")}

func Handler(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  path:=r.URL.Path
  if path=="/api" && r.URL.Query().Get("route")!="" { path="/api/"+strings.Trim(r.URL.Query().Get("route"),"/") }
  if !sameOrigin(r){jsonResponse(w,403,map[string]string{"error":"same-origin requests required"});return}
  if r.Method=="GET"&&path=="/api/health"{ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel();if err:=store.database(ctx);err!=nil{jsonResponse(w,503,map[string]any{"ok":false,"project":"PermitGraph","database":"unavailable"});return};jsonResponse(w,200,map[string]any{"ok":true,"project":"PermitGraph","database":"connected"});return}
  ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel();store.mu.Lock();defer store.mu.Unlock()
  state,err:=store.load(ctx);if err!=nil{jsonResponse(w,503,map[string]string{"error":"workspace database unavailable"});return}
  if r.Method=="GET"&&path=="/api/workspace"{jsonResponse(w,200,report(state,10000));return}
  if r.Method=="GET"&&path=="/api/export"{w.Header().Set("Content-Disposition","attachment; filename=\"permitgraph-review.json\"");jsonResponse(w,200,report(state,10000));return}
  if r.Method!="POST"{jsonResponse(w,404,map[string]string{"error":"route not found"});return}
  if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){jsonResponse(w,415,map[string]string{"error":"JSON required"});return}
  if r.Header.Get("X-Workspace")!="PermitGraph"{jsonResponse(w,403,map[string]string{"error":"workspace header required"});return}
  var input struct{
    Snapshot json.RawMessage `json:"snapshot"`; At string `json:"at"`; MFA *bool `json:"mfa"`; Source string `json:"source"`; Budget int `json:"budget"`; ExpectedVersion int `json:"expectedVersion"`; Content string `json:"content"`; Forbidden []graph.Request `json:"forbidden"`; Required []graph.Request `json:"required"`; Removed []string `json:"removed"`
  }
  d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,8<<20));d.DisallowUnknownFields();if err:=d.Decode(&input);err!=nil{jsonResponse(w,400,map[string]string{"error":err.Error()});return};if d.Decode(new(any))!=io.EOF{jsonResponse(w,400,map[string]string{"error":"one JSON object required"});return}
  if input.ExpectedVersion!=0&&input.ExpectedVersion!=state.Version{jsonResponse(w,409,map[string]string{"error":"workspace version changed; reload before editing"});return}
  next:=state;if input.At!=""{next.At=input.At};if input.MFA!=nil{next.MFA=*input.MFA};graphCtx,err:=contextFor(next.At,next.MFA);if err!=nil{jsonResponse(w,400,map[string]string{"error":"invalid review time"});return}
  budget:=input.Budget;if budget==0{budget=10000};if budget<1||budget>20000{jsonResponse(w,400,map[string]string{"error":"budget must be 1..20000"});return}
  switch path{
  case "/api/snapshot": next.Snapshot,err=readModel(input.Snapshot)
  case "/api/csv": next.Snapshot,err=csvSnapshot(input.Content,input.Forbidden,input.Required)
  case "/api/plan":
  case "/api/simulate": removed:=map[string]bool{};for _,id:=range input.Removed{removed[id]=true};a,e:=graph.Analyze(next.Snapshot,graphCtx,removed);if e!=nil{jsonResponse(w,400,map[string]string{"error":e.Error()})}else{jsonResponse(w,200,a)};return
  default:jsonResponse(w,404,map[string]string{"error":"route not found"});return
  }
  if err!=nil{jsonResponse(w,400,map[string]string{"error":err.Error()});return};if input.Source!=""{if len(input.Source)>160{jsonResponse(w,400,map[string]string{"error":"source name is too long"});return};next.Source=input.Source}
  next.Version++;next.History=append(append([]map[string]any{},state.History...),map[string]any{"operation":strings.TrimPrefix(path,"/api/"),"at":time.Now().UTC().Format(time.RFC3339),"source":next.Source,"version":next.Version});if len(next.History)>50{next.History=next.History[len(next.History)-50:]}
  if err:=store.save(ctx,next);err!=nil{jsonResponse(w,500,map[string]string{"error":"workspace could not be saved"});return};jsonResponse(w,200,report(next,budget))
}
func readModel(data []byte)(graph.Snapshot,error){var s graph.Snapshot;if len(data)==0{return s,errors.New("snapshot is required")};d:=json.NewDecoder(strings.NewReader(string(data)));d.DisallowUnknownFields();if err:=d.Decode(&s);err!=nil{return s,err};if d.Decode(new(any))!=io.EOF{return s,errors.New("expected one JSON snapshot")};return s,graph.Validate(s)}
func csvSnapshot(content string,forbidden,required []graph.Request)(graph.Snapshot,error){
  result:=graph.Snapshot{Version:1,Name:"Imported access inventory",Forbidden:forbidden,Required:required,Nodes:[]graph.Node{},Edges:[]graph.Edge{}};rows,err:=csv.NewReader(strings.NewReader(content)).ReadAll();if err!=nil||len(rows)<2{return result,errors.New("CSV must contain a header and at least one entitlement")}
  header:=[]string{"id","from","to","action","effect","removable","cost","requires_mfa","expires_at"};if strings.Join(rows[0],",")!=strings.Join(header,","){return result,fmt.Errorf("CSV header must be %s",strings.Join(header,","))}
  nodes:=map[string]string{};for i,row:=range rows[1:]{if len(row)!=len(header){return result,fmt.Errorf("CSV row %d has the wrong field count",i+2)};remove,e1:=strconv.ParseBool(row[5]);cost,e2:=strconv.Atoi(row[6]);mfa,e3:=strconv.ParseBool(row[7]);if e1!=nil||e2!=nil||e3!=nil{return result,fmt.Errorf("CSV row %d has invalid booleans or cost",i+2)};e:=graph.Edge{ID:row[0],From:row[1],To:row[2],Action:row[3],Effect:row[4],Removable:remove,Cost:cost,RequiresMFA:mfa,ExpiresAt:row[8]};result.Edges=append(result.Edges,e);if e.From!="*"&&nodes[e.From]==""{nodes[e.From]="identity"};if e.To!="*" {kind:="resource";if e.Action=="assume"{kind="role"};if old:=nodes[e.To];old!=""&&old!="identity"&&old!=kind{return result,errors.New("CSV uses a node as both a role and resource")};nodes[e.To]=kind}}
  ids:=[]string{};for id:=range nodes{ids=append(ids,id)};sort.Strings(ids);for _,id:=range ids{result.Nodes=append(result.Nodes,graph.Node{ID:id,Kind:nodes[id],Label:id})};return result,graph.Validate(result)
}