package models

import "time"

type UserRole string

const (
	RoleUser      UserRole = "user"
	RoleModerator UserRole = "moderator"
	RoleAdmin     UserRole = "admin"
)

type PointStatus string

const (
	PointStatusActive   PointStatus = "active"
	PointStatusInactive PointStatus = "inactive"
)

type RequestType string

const (
	RequestTypeCreate RequestType = "create"
	RequestTypeUpdate RequestType = "update"
	RequestTypeDelete RequestType = "delete"
)

type RequestStatus string

const (
	RequestStatusPending       RequestStatus = "pending"
	RequestStatusApproved      RequestStatus = "approved"
	RequestStatusRejected      RequestStatus = "rejected"
	RequestStatusNeedsRevision RequestStatus = "needs_revision"
)

type ContentStatus string

const (
	ContentStatusDraft     ContentStatus = "draft"
	ContentStatusPublished ContentStatus = "published"
	ContentStatusArchived  ContentStatus = "archived"
)

type EventStatus string

const (
	EventStatusUpcoming  EventStatus = "upcoming"
	EventStatusOngoing   EventStatus = "ongoing"
	EventStatusCompleted EventStatus = "completed"
	EventStatusCancelled EventStatus = "cancelled"
)

type EventType string

const (
	EventTypeCollection EventType = "collection"
	EventTypeFestival   EventType = "festival"
	EventTypeLecture    EventType = "lecture"
	EventTypeCleanup    EventType = "cleanup"
	EventTypeOther      EventType = "other"
)

type User struct {
	ID           uint64    `gorm:"primaryKey;column:id" json:"id"`
	Email        string    `gorm:"column:email;unique;not null" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;not null" json:"-"`
	Name         string    `gorm:"column:name" json:"name"`
	Role         UserRole  `gorm:"column:role;type:user_role;default:user" json:"role"`
	TelegramID   *int64    `gorm:"column:telegram_id;unique" json:"telegram_id,omitempty"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

type WasteType struct {
	ID          uint64 `gorm:"primaryKey;column:id" json:"id"`
	Name        string `gorm:"column:name;unique;not null" json:"name"`
	Description string `gorm:"column:description" json:"description"`
	Icon        string `gorm:"column:icon" json:"icon"`
}

func (WasteType) TableName() string {
	return "waste_types"
}

type RecyclingPoint struct {
	ID           uint64      `gorm:"primaryKey;column:id" json:"id"`
	Name         string      `gorm:"column:name;not null" json:"name"`
	Address      string      `gorm:"column:address;not null" json:"address"`
	Latitude     float64     `gorm:"column:latitude;not null" json:"latitude"`
	Longitude    float64     `gorm:"column:longitude;not null" json:"longitude"`
	WorkSchedule string      `gorm:"column:work_schedule" json:"work_schedule"`
	Contacts     string      `gorm:"column:contacts" json:"contacts"`
	Description  string      `gorm:"column:description" json:"description"`
	Status       PointStatus `gorm:"column:status;type:point_status;default:active" json:"status"`
	CreatedBy    *uint64     `gorm:"column:created_by" json:"created_by,omitempty"`
	CreatedAt    time.Time   `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time   `gorm:"column:updated_at" json:"updated_at"`

	Creator    *User       `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	WasteTypes []WasteType `gorm:"many2many:point_waste_types;joinForeignKey:PointID;joinReferences:WasteTypeID" json:"waste_types"`
}

func (RecyclingPoint) TableName() string {
	return "recycling_points"
}

type PointWasteType struct {
	PointID     uint64 `gorm:"primaryKey;column:point_id" json:"point_id"`
	WasteTypeID uint64 `gorm:"primaryKey;column:waste_type_id" json:"waste_type_id"`
}

func (PointWasteType) TableName() string {
	return "point_waste_types"
}

type PointRequest struct {
	ID               uint64        `gorm:"primaryKey;column:id" json:"id"`
	UserID           uint64        `gorm:"column:user_id;not null" json:"user_id"`
	ModeratorID      *uint64       `gorm:"column:moderator_id" json:"moderator_id,omitempty"`
	RequestType      RequestType   `gorm:"column:request_type;type:request_type;not null" json:"request_type"`
	PointID          *uint64       `gorm:"column:point_id" json:"point_id,omitempty"`
	Name             string        `gorm:"column:name;not null" json:"name"`
	Address          string        `gorm:"column:address;not null" json:"address"`
	Latitude         float64       `gorm:"column:latitude;not null" json:"latitude"`
	Longitude        float64       `gorm:"column:longitude;not null" json:"longitude"`
	WorkSchedule     string        `gorm:"column:work_schedule" json:"work_schedule"`
	Contacts         string        `gorm:"column:contacts" json:"contacts"`
	Description      string        `gorm:"column:description" json:"description"`
	Status           RequestStatus `gorm:"column:status;type:request_status;default:pending" json:"status"`
	ModeratorComment string        `gorm:"column:moderator_comment" json:"moderator_comment"`
	CreatedAt        time.Time     `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time     `gorm:"column:updated_at" json:"updated_at"`
	ModeratedAt      *time.Time    `gorm:"column:moderated_at" json:"moderated_at,omitempty"`

	User       User            `gorm:"foreignKey:UserID" json:"user"`
	Moderator  *User           `gorm:"foreignKey:ModeratorID" json:"moderator,omitempty"`
	Point      *RecyclingPoint `gorm:"foreignKey:PointID" json:"point,omitempty"`
	WasteTypes []WasteType     `gorm:"many2many:point_request_waste_types;joinForeignKey:RequestID;joinReferences:WasteTypeID" json:"waste_types"`
}

func (PointRequest) TableName() string {
	return "point_requests"
}

type BrandCategory struct {
	ID          uint64 `gorm:"primaryKey;column:id" json:"id"`
	Name        string `gorm:"column:name;unique;not null" json:"name"`
	Description string `gorm:"column:description" json:"description"`
}

func (BrandCategory) TableName() string {
	return "brand_categories"
}

type EcoBrand struct {
	ID             uint64        `gorm:"primaryKey;column:id" json:"id"`
	Name           string        `gorm:"column:name;not null" json:"name"`
	CategoryID     *uint64       `gorm:"column:category_id" json:"category_id,omitempty"`
	Description    string        `gorm:"column:description" json:"description"`
	EcoPolicy      string        `gorm:"column:eco_policy" json:"eco_policy"`
	Certifications string        `gorm:"column:certifications" json:"certifications"`
	Website        string        `gorm:"column:website" json:"website"`
	LogoURL        string        `gorm:"column:logo_url" json:"logo_url"`
	Status         ContentStatus `gorm:"column:status;type:content_status;default:published" json:"status"`
	CreatedAt      time.Time     `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time     `gorm:"column:updated_at" json:"updated_at"`

	Category *BrandCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (EcoBrand) TableName() string {
	return "eco_brands"
}

type ArticleCategory struct {
	ID          uint64 `gorm:"primaryKey;column:id" json:"id"`
	Name        string `gorm:"column:name;unique;not null" json:"name"`
	Description string `gorm:"column:description" json:"description"`
}

func (ArticleCategory) TableName() string {
	return "article_categories"
}

type Article struct {
	ID            uint64        `gorm:"primaryKey;column:id" json:"id"`
	Title         string        `gorm:"column:title;not null" json:"title"`
	Slug          string        `gorm:"column:slug;unique;not null" json:"slug"`
	Content       string        `gorm:"column:content;not null" json:"content"`
	PreviewText   string        `gorm:"column:preview_text" json:"preview_text"`
	CoverImageURL string        `gorm:"column:cover_image_url" json:"cover_image_url"`
	CategoryID    *uint64       `gorm:"column:category_id" json:"category_id,omitempty"`
	AuthorID      *uint64       `gorm:"column:author_id" json:"author_id,omitempty"`
	Status        ContentStatus `gorm:"column:status;type:content_status;default:draft" json:"status"`
	ViewsCount    int           `gorm:"column:views_count;default:0" json:"views_count"`
	PublishedAt   *time.Time    `gorm:"column:published_at" json:"published_at,omitempty"`
	CreatedAt     time.Time     `gorm:"column:created_at" json:"created_at"`
	UpdatedAt     time.Time     `gorm:"column:updated_at" json:"updated_at"`

	Category *ArticleCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Author   *User            `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Tags     []Tag            `gorm:"many2many:article_tags;joinForeignKey:ArticleID;joinReferences:TagID" json:"tags"`
}

func (Article) TableName() string {
	return "articles"
}

type Tag struct {
	ID   uint64 `gorm:"primaryKey;column:id" json:"id"`
	Name string `gorm:"column:name;unique;not null" json:"name"`
	Slug string `gorm:"column:slug;unique;not null" json:"slug"`
}

func (Tag) TableName() string {
	return "tags"
}

type Event struct {
	ID          uint64      `gorm:"primaryKey;column:id" json:"id"`
	Title       string      `gorm:"column:title;not null" json:"title"`
	Description string      `gorm:"column:description" json:"description"`
	EventType   EventType   `gorm:"column:event_type;type:event_type;default:other" json:"event_type"`
	Address     string      `gorm:"column:address" json:"address"`
	Latitude    *float64    `gorm:"column:latitude" json:"latitude,omitempty"`
	Longitude   *float64    `gorm:"column:longitude" json:"longitude,omitempty"`
	StartTime   time.Time   `gorm:"column:start_time;not null" json:"start_time"`
	EndTime     *time.Time  `gorm:"column:end_time" json:"end_time,omitempty"`
	Organizer   string      `gorm:"column:organizer" json:"organizer"`
	Status      EventStatus `gorm:"column:status;type:event_status;default:upcoming" json:"status"`
	CreatedBy   *uint64     `gorm:"column:created_by" json:"created_by,omitempty"`
	CreatedAt   time.Time   `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"column:updated_at" json:"updated_at"`

	Creator     *User  `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	Subscribers []User `gorm:"many2many:event_subscriptions;joinForeignKey:EventID;joinReferences:UserID" json:"subscribers,omitempty"`
}

func (Event) TableName() string {
	return "events"
}

type EventSubscription struct {
	UserID                 uint64    `gorm:"primaryKey;column:user_id" json:"user_id"`
	EventID                uint64    `gorm:"primaryKey;column:event_id" json:"event_id"`
	ReminderBeforeDaySent  bool      `gorm:"column:reminder_before_day_sent;default:false" json:"reminder_before_day_sent"`
	ReminderBeforeHourSent bool      `gorm:"column:reminder_before_hour_sent;default:false" json:"reminder_before_hour_sent"`
	CreatedAt              time.Time `gorm:"column:created_at" json:"created_at"`

	User  User  `gorm:"foreignKey:UserID" json:"user"`
	Event Event `gorm:"foreignKey:EventID" json:"event"`
}

func (EventSubscription) TableName() string {
	return "event_subscriptions"
}

type FavoritePoint struct {
	UserID    uint64    `gorm:"primaryKey;column:user_id" json:"user_id"`
	PointID   uint64    `gorm:"primaryKey;column:point_id" json:"point_id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`

	User  User           `gorm:"foreignKey:UserID" json:"user"`
	Point RecyclingPoint `gorm:"foreignKey:PointID" json:"point"`
}

func (FavoritePoint) TableName() string {
	return "favorite_points"
}

type FavoriteArticle struct {
	UserID    uint64    `gorm:"primaryKey;column:user_id" json:"user_id"`
	ArticleID uint64    `gorm:"primaryKey;column:article_id" json:"article_id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`

	User    User    `gorm:"foreignKey:UserID" json:"user"`
	Article Article `gorm:"foreignKey:ArticleID" json:"article"`
}

func (FavoriteArticle) TableName() string {
	return "favorite_articles"
}

type EcoTip struct {
	ID        uint64    `gorm:"primaryKey;column:id" json:"id"`
	Title     string    `gorm:"column:title" json:"title"`
	Content   string    `gorm:"column:content;not null" json:"content"`
	Category  string    `gorm:"column:category" json:"category"`
	IsActive  bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (EcoTip) TableName() string {
	return "eco_tips"
}

type PointRequestWasteType struct {
	RequestID   uint64 `gorm:"primaryKey;column:request_id" json:"request_id"`
	WasteTypeID uint64 `gorm:"primaryKey;column:waste_type_id" json:"waste_type_id"`
}

func (PointRequestWasteType) TableName() string {
	return "point_request_waste_types"
}

type FeedbackStatus string

const (
	FeedbackStatusNew        FeedbackStatus = "new"
	FeedbackStatusInProgress FeedbackStatus = "in_progress"
	FeedbackStatusResolved   FeedbackStatus = "resolved"
	FeedbackStatusRejected   FeedbackStatus = "rejected"
)

type FeedbackRequest struct {
	ID               uint64         `gorm:"primaryKey;column:id" json:"id"`
	UserID           *uint64        `gorm:"column:user_id" json:"user_id,omitempty"`
	Name             string         `gorm:"column:name;not null" json:"name"`
	Email            string         `gorm:"column:email" json:"email"`
	Message          string         `gorm:"column:message;not null" json:"message"`
	Status           FeedbackStatus `gorm:"column:status;type:feedback_status;default:new" json:"status"`
	ModeratorComment string         `gorm:"column:moderator_comment" json:"moderator_comment"`
	CreatedAt        time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (FeedbackRequest) TableName() string {
	return "feedback_requests"
}

type WasteEffectFactor struct {
	ID                 uint64  `gorm:"primaryKey;column:id" json:"id"`
	WasteTypeName      string  `gorm:"column:waste_type_name;unique;not null" json:"waste_type_name"`
	CO2KgPerKg         float64 `gorm:"column:co2_kg_per_kg;not null" json:"co2_kg_per_kg"`
	WaterLitersPerKg   float64 `gorm:"column:water_liters_per_kg;not null" json:"water_liters_per_kg"`
	EnergyKWhPerKg     float64 `gorm:"column:energy_kwh_per_kg;not null" json:"energy_kwh_per_kg"`
	LandfillKgPerKg    float64 `gorm:"column:landfill_kg_per_kg;not null" json:"landfill_kg_per_kg"`
	RecommendationText string  `gorm:"column:recommendation_text" json:"recommendation_text"`
}

func (WasteEffectFactor) TableName() string {
	return "waste_effect_factors"
}

type RecyclingRecord struct {
	ID          uint64    `gorm:"primaryKey;column:id" json:"id"`
	UserID      uint64    `gorm:"column:user_id;not null" json:"user_id"`
	WasteTypeID uint64    `gorm:"column:waste_type_id;not null" json:"waste_type_id"`
	PointID     *uint64   `gorm:"column:point_id" json:"point_id,omitempty"`
	WeightKg    float64   `gorm:"column:weight_kg;not null" json:"weight_kg"`
	RecordedAt  time.Time `gorm:"column:recorded_at;not null" json:"recorded_at"`
	Comment     string    `gorm:"column:comment" json:"comment"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`

	User      User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
	WasteType WasteType       `gorm:"foreignKey:WasteTypeID" json:"waste_type"`
	Point     *RecyclingPoint `gorm:"foreignKey:PointID" json:"point,omitempty"`
}

func (RecyclingRecord) TableName() string {
	return "recycling_records"
}
