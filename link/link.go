package link

import (
  "context"
  "gorm.io/gorm"

	"github.com/ne006/url_shortener/db"
)

type Link struct {
  gorm.Model
  URL string `gorm:"not null"`
  UID string `gorm:"not null;uniqueIndex"`
}

func Create(c context.Context, aLink Link) (Link, error) {
	theDb := db.DB()
	result := gorm.WithResult()

	if createErr := gorm.G[Link](theDb, result).Create(c, &aLink); createErr != nil {
    return aLink, createErr
  } else {
    return aLink, nil
  }
}

func Show(c context.Context, uid string) (Link, error) {
  theDb := db.DB()

  return gorm.G[Link](theDb).Where("uid = ?", uid).First(c)
}

func Delete(c context.Context, id string) (error) {
  theDb := db.DB()

  _, err := gorm.G[Link](theDb).Where("id = ?", id).Delete(c)

  return err
}