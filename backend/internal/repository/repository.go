package repository

import "gorm.io/gorm"

type Repository struct {
	Brands           *BrandRepository
	BrandCategories  *BrandCategoryRepository
	Events           *EventRepository
	Users            *UserRepository
	WasteTypes       *WasteTypeRepository
	RecyclingPoints  *RecyclingPointRepository
	PointRequests    *PointRequestRepository
	RecyclingRecords *RecyclingRecordRepository
	Articles         *ArticleRepository
	Feedback         *FeedbackRepository
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		Brands:           NewBrandRepository(db),
		BrandCategories:  NewBrandCategoryRepository(db),
		Events:           NewEventRepository(db),
		Users:            NewUserRepository(db),
		WasteTypes:       NewWasteTypeRepository(db),
		RecyclingPoints:  NewRecyclingPointRepository(db),
		PointRequests:    NewPointRequestRepository(db),
		RecyclingRecords: NewRecyclingRecordRepository(db),
		Articles:         NewArticleRepository(db),
		Feedback:         NewFeedbackRepository(db),
	}
}
