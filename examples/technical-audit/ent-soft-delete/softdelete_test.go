package audit
import("context";"fmt";"testing";"time";"entgo.io/ent";"entgo.io/ent/dialect/sql";gen "example.com/ent-audit/ent";"example.com/ent-audit/ent/hook";"example.com/ent-audit/ent/item";_ "github.com/mattn/go-sqlite3")
func softDeleteHook() ent.Hook {
    type softDeleteMutation interface {
        SetOp(ent.Op)
        Client() *gen.Client
        WhereP(...func(*sql.Selector))
        SetDeletedAt(time.Time)
    }

    return hook.On(
        func(next ent.Mutator) ent.Mutator {
            return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
                sm, ok := m.(softDeleteMutation)
                if !ok {
                    return nil, fmt.Errorf("unexpected mutation type %T", m)
                }

                sm.WhereP(sql.FieldIsNull("deleted_at"))
                sm.SetOp(ent.OpUpdate)
                sm.SetDeletedAt(time.Now())
                return sm.Client().Mutate(ctx, m)
            })
        },
        ent.OpDeleteOne|ent.OpDelete,
    )
}

func TestSoftDeleteKeepsRows(t *testing.T){
 ctx:=context.Background()
 c,err:=gen.Open("sqlite3","file:audit?mode=memory&cache=shared&_fk=1");if err!=nil{t.Fatal(err)};defer c.Close()
 if err=c.Schema.Create(ctx);err!=nil{t.Fatal(err)}
 c.Item.Use(softDeleteHook())
 first:=c.Item.Create().SetName("first").SaveX(ctx)
 c.Item.Create().SetName("second").SaveX(ctx)
 if err=c.Item.DeleteOneID(first.ID).Exec(ctx);err!=nil{t.Fatal(err)}
 if n:=c.Item.Query().CountX(ctx);n!=2{t.Fatalf("physical deletion: %d",n)}
 if n:=c.Item.Query().Where(item.DeletedAtIsNil()).CountX(ctx);n!=1{t.Fatalf("active %d",n)}
 if n,err:=c.Item.Delete().Exec(ctx);err!=nil||n!=1{t.Fatalf("bulk: %d %v",n,err)}
 if n:=c.Item.Query().Where(item.DeletedAtIsNil()).CountX(ctx);n!=0{t.Fatalf("active %d",n)}
 if n:=c.Item.Query().CountX(ctx);n!=2{t.Fatalf("physical deletion: %d",n)}
}
