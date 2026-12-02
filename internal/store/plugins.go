package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AmpedWasTaken/AmpedCore/internal/pluginmeta"
)

// InstallPlugin registers validated metadata only. No plugin files are run,
// downloaded or loaded. Updates use an explicit compare-and-swap.
func (s *Store) InstallPlugin(ctx context.Context,m pluginmeta.Manifest,update bool) error {
	if err:=m.Validate();err!=nil{return err}
	data,err:=json.Marshal(m)
	if err!=nil{return err}
	if len(data)>16384{return fmt.Errorf("manifest exceeds storage limit")}
	if !update {
		_,err=s.db.ExecContext(ctx,"INSERT INTO plugins(id,version,manifest) VALUES(?,?,?)",m.ID,m.Version,string(data))
		return err
	}
	old,err:=s.Plugin(ctx,m.ID)
	if err!=nil{return err}
	if old.Version==m.Version{return fmt.Errorf("plugin version already installed")}
	result,err:=s.db.ExecContext(ctx,"UPDATE plugins SET version=?,manifest=? WHERE id=? AND version=?",m.Version,string(data),m.ID,old.Version)
	if err!=nil{return err}
	n,err:=result.RowsAffected()
	if err!=nil{return err}
	if n!=1{return fmt.Errorf("plugin changed concurrently")}
	return nil
}

func (s *Store) Plugin(ctx context.Context,id string)(pluginmeta.Manifest,error){
	var m pluginmeta.Manifest
	var data string
	err:=s.db.QueryRowContext(ctx,"SELECT manifest FROM plugins WHERE id=?",id).Scan(&data)
	if err!=nil{return m,err}
	if err:=json.Unmarshal([]byte(data),&m);err!=nil{return m,err}
	if err:=m.Validate();err!=nil{return m,err}
	if m.ID!=id{return m,fmt.Errorf("plugin identity mismatch")}
	return m,nil
}

func (s *Store) Plugins(ctx context.Context,limit int)([]pluginmeta.Manifest,error){
	if limit<1 || limit>1000{return nil,fmt.Errorf("invalid plugin limit")}
	rows,err:=s.db.QueryContext(ctx,"SELECT id,manifest FROM plugins ORDER BY id LIMIT ?",limit)
	if err!=nil{return nil,err}
	defer rows.Close()
	result:=make([]pluginmeta.Manifest,0)
	for rows.Next(){
		var id,data string
		var m pluginmeta.Manifest
		if err:=rows.Scan(&id,&data);err!=nil{return nil,err}
		if err:=json.Unmarshal([]byte(data),&m);err!=nil{return nil,err}
		if err:=m.Validate();err!=nil{return nil,err}
		if id!=m.ID{return nil,fmt.Errorf("plugin identity mismatch")}
		result=append(result,m)
	}
	return result,rows.Err()
}

func (s *Store) RemovePlugin(ctx context.Context,id string)error{
	r,err:=s.db.ExecContext(ctx,"DELETE FROM plugins WHERE id=?",id)
	if err!=nil{return err}
	n,err:=r.RowsAffected()
	if err!=nil{return err}
	if n!=1{return fmt.Errorf("plugin not installed")}
	return nil
}
