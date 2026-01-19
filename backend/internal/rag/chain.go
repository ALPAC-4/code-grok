package rag

import (
	"context"
)

type Response struct {
	Answer  string     `json:"answer"`
	Sources []Document `json:"sources"`
}

type RAGChain struct {
	retriever  *Retriever
	generator  *Generator
	codeReader *CodeReader
}

func NewRAGChain(retriever *Retriever, generator *Generator, codeReader *CodeReader) *RAGChain {
	return &RAGChain{
		retriever:  retriever,
		generator:  generator,
		codeReader: codeReader,
	}
}

func (c *RAGChain) Run(ctx context.Context, question string) (*Response, error) {
	docs, err := c.retriever.Search(ctx, question, 5, nil)
	if err != nil {
		return nil, err
	}

	// Enrich documents with actual source code
	docs = c.codeReader.EnrichDocumentsWithCode(docs)

	answer, err := c.generator.Generate(ctx, question, docs)
	if err != nil {
		return nil, err
	}

	return &Response{Answer: answer, Sources: docs}, nil
}

func (c *RAGChain) RunStream(ctx context.Context, req GenerateStreamRequest) ([]Document, <-chan string, <-chan error, error) {
	docs, err := c.retriever.Search(ctx, req.Question, 5, req.History)
	if err != nil {
		return nil, nil, nil, err
	}

	// Enrich documents with actual source code
	docs = c.codeReader.EnrichDocumentsWithCode(docs)

	req.Context = docs
	chunks, errs := c.generator.GenerateStream(ctx, req)

	return docs, chunks, errs, nil
}
