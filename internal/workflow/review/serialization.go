package review

import (
	"github.com/cloudwego/eino/schema"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func init() {
	schema.Register[*domain.ContractReviewTask]()
	schema.Register[domain.SpecialistFinding]()
	schema.Register[*humanReviewState]()
	schema.Register[*humanReviewInterruptInfo]()
}
