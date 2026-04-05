package domain

import "errors"

const MaxReviewUploadFileBytes = 15 << 20

var ErrReviewUploadTooLarge = errors.New("单个合同文件不能超过 15 MB，请压缩或拆分后再提交。")
