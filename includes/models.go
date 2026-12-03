package includes

import "time"

type DateHistoryModelMixin struct {
    CreatedAt time.Time
    UpdatedAt time.Time
}

type PrimaryKeyModelMixin struct {
    ID int64
}