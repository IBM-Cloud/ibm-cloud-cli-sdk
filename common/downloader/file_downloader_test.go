package downloader

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/IBM-Cloud/ibm-cloud-cli-sdk/common/file_helpers"
)

type DownloadTestSuite struct {
	suite.Suite
	downloader *FileDownloader
}

func TestDownloadTestSuite(t *testing.T) {
	suite.Run(t, new(DownloadTestSuite))
}

func (suite *DownloadTestSuite) SetupTest() {
	tmpDir, err := os.MkdirTemp("", "testfiledownload")
	suite.NoError(err)
	suite.downloader = New(tmpDir)
}

func (suite *DownloadTestSuite) TearDownTest() {
	if suite.downloader.SaveDir != "" {
		os.RemoveAll(suite.downloader.SaveDir)
	}
}

func (suite *DownloadTestSuite) TestDownload_GetFileNameFromHeader() {
	assert := assert.New(suite.T())

	resp := "this is the file content"
	fileServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="test.txt"`)
		fmt.Fprint(w, resp)
	}))

	dest, size, err := suite.downloader.Download(fileServer.URL)

	assert.NoError(err)
	assert.Equal(dest, filepath.Join(suite.downloader.SaveDir, "test.txt"))
	assert.True(file_helpers.FileExists(dest))
	assert.Equal(size, int64(len(resp)))
}

func (suite *DownloadTestSuite) TestDownload_GetFileNameFromURL() {
	assert := assert.New(suite.T())

	fileServer := CreateServerReturnContent("123")
	defer fileServer.Close()

	dest, _, err := suite.downloader.Download(fileServer.URL + "/test.txt")

	assert.NoError(err)
	assert.Equal(dest, filepath.Join(suite.downloader.SaveDir, "test.txt"))
	assert.True(file_helpers.FileExists(dest))
}

func (suite *DownloadTestSuite) TestDownload_SaveAsIndexHTML() {
	assert := assert.New(suite.T())

	fileServer := CreateServerReturnContent("123")
	defer fileServer.Close()

	dest, _, err := suite.downloader.Download(fileServer.URL)

	assert.NoError(err)
	assert.Equal(dest, filepath.Join(suite.downloader.SaveDir, "index.html"))
	assert.True(file_helpers.FileExists(dest))
}

func (suite *DownloadTestSuite) TestDownloadTo() {
	assert := assert.New(suite.T())

	fileServer := CreateServerReturnContent("123")
	defer fileServer.Close()

	dest, _, err := suite.downloader.DownloadTo(fileServer.URL, "out")

	assert.NoError(err)
	assert.Equal(dest, filepath.Join(suite.downloader.SaveDir, "out"))
	assert.True(file_helpers.FileExists(dest))
}

func (suite *DownloadTestSuite) TestDownloadSaveDirNotSet() {
	assert := assert.New(suite.T())

	fileServer := CreateServerReturnContent("123")
	defer fileServer.Close()

	suite.downloader = new(FileDownloader)
	dest, _, err := suite.downloader.Download(fileServer.URL + "/test.txt")
	defer os.Remove(dest)

	assert.NoError(err)
	assert.True(file_helpers.FileExists(dest))
	assert.Equal(filepath.Dir(dest), ".")
}

// TestDownload_TraversalInContentDisposition verifies that a server-supplied
// Content-Disposition filename containing path traversal components is reduced
// to a bare basename and written inside SaveDir, not outside it.
func (suite *DownloadTestSuite) TestDownload_TraversalInContentDisposition() {
	assert := assert.New(suite.T())

	fileServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="../outside-marker.txt"`)
		fmt.Fprint(w, "IBM-SDK-PATH-TRAVERSAL-MARKER")
	}))
	defer fileServer.Close()

	dest, _, err := suite.downloader.Download(fileServer.URL)

	assert.NoError(err)
	assert.Equal(filepath.Join(suite.downloader.SaveDir, "outside-marker.txt"), dest)
	// Must be inside SaveDir, not in the parent.
	assert.Equal(suite.downloader.SaveDir, filepath.Dir(dest))
}

// TestDownloadTo_TraversalInCallerName verifies that a caller-supplied output
// name containing path traversal components is rejected with an error.
func (suite *DownloadTestSuite) TestDownloadTo_TraversalInCallerName() {
	assert := assert.New(suite.T())

	fileServer := CreateServerReturnContent("IBM-SDK-PATH-TRAVERSAL-MARKER")
	defer fileServer.Close()

	_, _, err := suite.downloader.DownloadTo(fileServer.URL, "../outside-caller.txt")

	assert.Error(err)
	assert.Contains(err.Error(), "is outside the configured download directory")
}

func (suite *DownloadTestSuite) TestDownloadRequestHeader() {
	assert := assert.New(suite.T())

	fileServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(r.Header.Get("Accept-Language"), "en_US")
	}))
	defer fileServer.Close()

	h := http.Header{}
	h.Add("Accept-Language", "en_US")
	suite.downloader.DefaultHeader = h
	suite.downloader.Download(fileServer.URL + "/test.txt")
}

func CreateServerReturnContent(content string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "this is the file content")
	}))
}
