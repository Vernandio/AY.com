package model

type NotificationSettings struct {
    UserID     string `gorm:"primaryKey;type:text"` 
    IsLike     bool   `gorm:"type:boolean;default:true"`        
    IsRepost   bool   `gorm:"type:boolean;default:true"`        
    IsFollow   bool   `gorm:"type:boolean;default:true"`        
    IsMention bool   `gorm:"type:boolean;default:true"`      
    IsCommunity bool  `gorm:"type:boolean;default:true"`        
}
