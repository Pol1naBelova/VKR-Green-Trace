package usecase

import "green-trace/internal/repository"

type Usecase struct {
	Brands           *BrandUsecase
	BrandCategories  *BrandCategoryUsecase
	Events           *EventUsecase
	Users            *UserUsecase
	WasteTypes       *WasteTypeUsecase
	RecyclingPoints  *RecyclingPointUsecase
	PointRequests    *PointRequestUsecase
	RecyclingRecords *RecyclingRecordUsecase
	Articles         *ArticleUsecase
	Feedback         *FeedbackUsecase
}

func New(repos *repository.Repository) *Usecase {
	return &Usecase{
		Brands:           NewBrandUsecase(repos.Brands),
		BrandCategories:  NewBrandCategoryUsecase(repos.BrandCategories),
		Events:           NewEventUsecase(repos.Events),
		Users:            NewUserUsecase(repos.Users),
		WasteTypes:       NewWasteTypeUsecase(repos.WasteTypes),
		RecyclingPoints:  NewRecyclingPointUsecase(repos.RecyclingPoints),
		PointRequests:    NewPointRequestUsecase(repos.PointRequests),
		RecyclingRecords: NewRecyclingRecordUsecase(repos.RecyclingRecords),
		Articles:         NewArticleUsecase(repos.Articles),
		Feedback:         NewFeedbackUsecase(repos.Feedback),
	}
}
