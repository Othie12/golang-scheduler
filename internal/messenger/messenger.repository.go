package messenger

import (
	"gorm.io/gorm"
	"scoul.com/scoul-scheduler/internal/db"
)

type MessengerRepo struct{}

func NewRepo() *MessengerRepo {
	return &MessengerRepo{}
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
	return db.RemoteDB.Model(&db.DT_TEMP_TEXTMSG{}).Update("NU_FLAG", 1).Error
}

func (r *MessengerRepo) SaveSendMsgResult(rslt db.SentMSGResult) error {
	return db.LocalSQLiteDB.Create(rslt).Error
}
