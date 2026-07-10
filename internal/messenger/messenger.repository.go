package messenger

import (
	"gorm.io/gorm"
	"scoul.com/scoul-scheduler/internal/db"
)

type MessengerRepo struct{}

func NewRepo() *MessengerRepo {
	return &MessengerRepo{}
}

func (r *MessengerRepo) SeedForTest() error {
	var data db.DT_TEMP_TEXTMSG

	tx := db.RemoteDB.Model(&db.DT_TEMP_TEXTMSG{}).Limit(1).Find(&data)
	if tx.Error != nil {
		return tx.Error
	}

	if tx.RowsAffected > 0 {
		return nil
	}

	data = db.DT_TEMP_TEXTMSG{
		VC_WBNO_DT: "WBS002176718-JUN-26",
		VC_CONTACT: "0706648953",
		VC_MESSAGE: "SCOUL-SYS OGR14181CDN GCD261608659 WB-NO WBS0021767 V-NO UBE-729J GROSS-WT=19.54 Tons@18-JUN-2026 10:08:20",
		NU_FLAG:    "0",
	}

	return db.RemoteDB.Create(&data).Error
}

func (r *MessengerRepo) PickMsgToSend() (*TempTextMsg, error) {
	var msg TempTextMsg

	res := db.RemoteDB.Table("DT_TEMP_TEXTMSG").
		Where("NU_FLAG = ?", 0).
		Select("VC_CONTACT AS V_CONTACT, VC_MESSAGE AS V_MESSAGE").
		Limit(1).
		Scan(&msg)
	if res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, res.Error
	}

	if res.RowsAffected == 0 {
		return nil, nil
	}

	return &msg, nil
}

func (r *MessengerRepo) UpdateNuFlag() error {
	return db.RemoteDB.Model(&db.DT_TEMP_TEXTMSG{}).Where("NU_FLAG = ?", 0).Update("NU_FLAG", 1).Error
}

func (r *MessengerRepo) SaveSendMsgResult(rslt db.SentMSGResult) error {
	return db.LocalSQLiteDB.Create(rslt).Error
}
