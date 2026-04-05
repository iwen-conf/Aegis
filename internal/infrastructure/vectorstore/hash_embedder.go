package vectorstore

import (
	"context"
	"encoding/binary"
	"hash/fnv"
	"math"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
)

type HashEmbedder struct {
	dimensions int
}

func NewHashEmbedder(dimensions int) *HashEmbedder {
	if dimensions <= 0 {
		dimensions = defaultVectorDimensions
	}
	return &HashEmbedder{dimensions: dimensions}
}

func (h *HashEmbedder) Dimensions() int {
	return h.dimensions
}

func (h *HashEmbedder) EmbedTexts(_ context.Context, inputs []string) ([][]float64, error) {
	result := make([][]float64, 0, len(inputs))
	for _, input := range inputs {
		terms := retriever.KnowledgeTerms(input, "")
		vector := make([]float64, h.dimensions)
		for _, term := range terms {
			hash := fnv.New64a()
			_, _ = hash.Write([]byte(term))
			index := int(binary.BigEndian.Uint64(hash.Sum(nil)) % uint64(h.dimensions))
			vector[index]++
		}

		norm := 0.0
		for _, value := range vector {
			norm += value * value
		}
		if norm > 0 {
			norm = math.Sqrt(norm)
			for index := range vector {
				vector[index] = vector[index] / norm
			}
		}
		result = append(result, vector)
	}
	return result, nil
}

func (h *HashEmbedder) TestConnection(_ context.Context) (string, error) {
	return "当前使用本地 Hash 向量生成，不依赖外部 embedding 服务。", nil
}
