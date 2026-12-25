package winrm

import (
	"io"

	"github.com/d-strobel/gowindows/v2/winerror"
)

// dataErrReader returns its data and the error in the same Read.
type dataErrReader struct {
	data []byte
	err  error
}

func (r *dataErrReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.err
	}
	return n, nil
}

func (suite *WinRMUnitTestSuite) TestReadBody() {
	suite.Run("should prefer the size limit over a read error", func() {
		data, err := readBody(&dataErrReader{data: make([]byte, maxResponseSize+1), err: io.ErrUnexpectedEOF})
		suite.ErrorIs(err, errResponseTooLarge)
		suite.False(winerror.IsTransient(err))
		suite.Empty(data)
	})

	suite.Run("should return the read error within the size limit", func() {
		_, err := readBody(&dataErrReader{data: make([]byte, maxResponseSize), err: io.ErrUnexpectedEOF})
		suite.ErrorIs(err, io.ErrUnexpectedEOF)
	})
}
