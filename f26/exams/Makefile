MD := $(wildcard exam-*.md)
PDF := $(MD:.md=.pdf)

all: $(PDF)

%.pdf: %.md exam.latex io.lua
	pandoc $< -o $@ --template=exam.latex --lua-filter=io.lua --no-highlight --pdf-engine=pdflatex

clean:
	rm -f $(PDF)

.PHONY: all clean
