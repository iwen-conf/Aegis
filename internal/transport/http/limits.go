package http

import "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"

const multipartBodyHeadroomBytes = 1 << 20

// Allow multipart envelope overhead so a valid 15 MB file reaches business validation.
const MaxCreateReviewRequestBodyBytes = domain.MaxReviewUploadFileBytes + multipartBodyHeadroomBytes
