package renderer

import (
 "encoding/json"
 "testing"
 "github.com/stretchr/testify/require"
)

func TestSummaryMetricActionIsLocalizedClonedAndSerialized(t *testing.T) {
 value := Universal{List:&ListPage{Summary:&Summary{Items:[]SummaryItem{{ID:"waiting",Label:"Waiting",ValueField:"waiting",Action:&Action{ID:"open",Type:ActionRoute,LabelKey:"open_records",Route:RouteAction{Path:"/records",Query:map[string]interface{}{"status":"waiting"}}}}}}}}
 require.NoError(t,value.Validate())
 translated:=Localize(value,func(value,key string)string{if key!=""{return "translated:"+key};return value})
 require.Equal(t,"translated:open_records",translated.List.Summary.Items[0].Action.Label)
 require.Empty(t,translated.List.Summary.Items[0].Action.LabelKey)
 clone:=value.Clone()
 route:=clone.List.Summary.Items[0].Action.Route.(RouteAction)
 route.Query["status"]="done"
 require.Equal(t,"waiting",value.List.Summary.Items[0].Action.Route.(RouteAction).Query["status"])
 data,err:=json.Marshal(value);require.NoError(t,err)
 require.Contains(t,string(data),`"action":{"id":"open","type":"route"`)
 value.List.Summary.Items[0].Action.Control="invalid"
 require.ErrorContains(t,value.Validate(),`item "waiting" action`)
}
