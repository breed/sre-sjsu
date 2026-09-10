MD := $(wildcard quiz-*.md)
PDF := $(MD:.md=.pdf)

all: $(PDF)

%.pdf: %.md quiz.latex io.lua
	pandoc $< -o $@ --template=quiz.latex --lua-filter=io.lua --no-highlight --pdf-engine=pdflatex

clean:
	rm -f $(PDF)

.PHONY: all clean
