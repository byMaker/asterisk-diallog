package models

import (
	"time"
)

type CDR struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Calldate    time.Time `json:"calldate" gorm:"column:calldate;type:datetime"`
	Clid        string    `json:"clid" gorm:"column:clid;type:varchar(80)"`
	Src         string    `json:"src" gorm:"column:src;type:varchar(80)"`
	Dst         string    `json:"dst" gorm:"column:dst;type:varchar(80)"`
	Realdst     string    `json:"realdst" gorm:"column:realdst;type:varchar(80)"`
	Dcontext    string    `json:"dcontext" gorm:"column:dcontext;type:varchar(80)"`
	Channel     string    `json:"channel" gorm:"column:channel;type:varchar(80)"`
	Dstchannel  string    `json:"dstchannel" gorm:"column:dstchannel;type:varchar(80)"`
	Lastapp     string    `json:"lastapp" gorm:"column:lastapp;type:varchar(80)"`
	Lastdata    string    `json:"lastdata" gorm:"column:lastdata;type:varchar(80)"`
	Start       time.Time `json:"start" gorm:"column:start;type:datetime"`
	Answer      time.Time `json:"answer" gorm:"column:answer;type:datetime"`
	End         time.Time `json:"end" gorm:"column:end;type:datetime"`
	Duration    int       `json:"duration" gorm:"column:duration;type:int(11)"`
	Billsec     int       `json:"billsec" gorm:"column:billsec;type:int(11)"`
	Disposition string    `json:"disposition" gorm:"column:disposition;type:varchar(45)"`
	Amaflags    int       `json:"amaflags" gorm:"column:amaflags;type:int(11)"`
	Remoteip    string    `json:"remoteip" gorm:"column:remoteip;type:varchar(60)"`
	Accountcode string    `json:"accountcode" gorm:"column:accountcode;type:varchar(20)"`
	Peeraccount string    `json:"peeraccount" gorm:"column:peeraccount;type:varchar(20)"`
	Uniqueid    string    `json:"uniqueid" gorm:"column:uniqueid;type:varchar(32)"`
	Userfield   string    `json:"userfield" gorm:"column:userfield;type:varchar(255)"`
	Did         string    `json:"did" gorm:"column:did;type:varchar(50)"`
	Linkedid    string    `json:"linkedid" gorm:"column:linkedid;type:varchar(32)"`
	Sequence       int       `json:"sequence" gorm:"column:sequence;type:int(11)"`
	Filename       string    `json:"filename" gorm:"column:filename;type:varchar(255)"`
	Comment        string    `json:"comment" gorm:"column:comment;type:text"`
	HiddenFilename string    `json:"hidden_filename,omitempty" gorm:"-"`
	MinSizeLimit   int64     `json:"min_size_limit,omitempty" gorm:"-"`
	LegsCount      int       `json:"legs_count,omitempty" gorm:"->"`
	RecordingsCount int      `json:"recordings_count,omitempty" gorm:"->"`
	UniqueDstCount int       `json:"unique_dst_count,omitempty" gorm:"->"`
	BusinessStatus string    `json:"business_status,omitempty" gorm:"->"`
	Transcript     string    `json:"transcript,omitempty" gorm:"->"`
}

func (CDR) TableName() string {
	return "cdr"
}
