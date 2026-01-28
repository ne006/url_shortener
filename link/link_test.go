package link

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/ne006/url_shortener/db"
	"gorm.io/gorm"
	"context"
	"strconv"
)

type LinkTestSuite struct {
	suite.Suite
	db *gorm.DB
	context context.Context
}

func (suite *LinkTestSuite) SetupTest() {
	suite.db = db.DB()
	
	suite.db.Migrator().DropTable(&Link{})
	suite.db.AutoMigrate(&Link{})

	suite.context = context.Background()
}

func TestLinkTestSuite(t *testing.T) {
	suite.Run(t, new(LinkTestSuite))
}

func (suite *LinkTestSuite) TestCreate() {
	var count int64

	suite.db.Model(&Link{}).Count(&count)
	
	assert.Equal(suite.T(), count, int64(0))

	aLink, err := Create(suite.context, Link{URL: "https://example.org/a", UID: "Xjf1kdk"})

	suite.db.Model(&Link{}).Count(&count)

	assert.Equal(suite.T(), count, int64(1))
	
	assert.Equal(suite.T(), err, nil)
	assert.Equal(suite.T(), aLink.URL, "https://example.org/a")
	assert.Equal(suite.T(), aLink.UID, "Xjf1kdk")
}

func (suite *LinkTestSuite) TestShow() {
	Create(suite.context, Link{URL: "https://example.org/a", UID: "Xjf1kdk"})
	aLink, err := Show(suite.context, "Xjf1kdk")
	
	assert.Equal(suite.T(), err, nil)
	assert.Equal(suite.T(), aLink.URL, "https://example.org/a")
	assert.Equal(suite.T(), aLink.UID, "Xjf1kdk")
}

func (suite *LinkTestSuite) TestDelete() {
	aLink, _ := Create(suite.context, Link{URL: "https://example.org/a", UID: "Xjf1kdk"})
	id := strconv.FormatUint(uint64(aLink.ID), 10)

	err := Delete(suite.context, id)

	var count int64

	suite.db.Model(&Link{}).Where("uid = ?", "Xjf1kdk").Count(&count)
	
	assert.Equal(suite.T(), err, nil)
	assert.Equal(suite.T(), count, int64(0))
}