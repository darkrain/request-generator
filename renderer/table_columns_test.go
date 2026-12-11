package renderer

import (
 "encoding/json"
 "testing"
 "github.com/stretchr/testify/require"
)

func TestExplicitTableColumnsAreOwnedAndNotLocalized(t *testing.T) {
 value:=Universal{List:&ListPage{CardSchema:&CardSchema{TableColumns:[]string{"name","amount","created_at"},Title:&TextBinding{Field:"created_at"}}}}
 require.NoError(t,value.Validate())
 clone:=value.Clone();clone.List.CardSchema.TableColumns[0]="other"
 require.Equal(t,"name",value.List.CardSchema.TableColumns[0])
 translated:=Localize(value,func(value,key string)string{return "translated:"+value})
 require.Equal(t,[]string{"name","amount","created_at"},translated.List.CardSchema.TableColumns)
 payload,err:=json.Marshal(value);require.NoError(t,err)
 require.Contains(t,string(payload),`"table_columns":["name","amount","created_at"]`)
 for _,columns:=range [][]string{{""},{" name"},{"name","name"}}{
  require.Error(t,(&CardSchema{TableColumns:columns}).Validate())
 }
}
