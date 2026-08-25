package language

type BookGraph struct {
	nodes map[string]*WordNode
}

func NewBookGraph(words []string) *BookGraph {
	previousWord := ""
	graph := &BookGraph{
		nodes: make(map[string]*WordNode),
	}
	for _, word := range words {
		if !graph.wordWasAlreadyMapped(word) {
			graph.nodes[word] = newWordNode(word)
		}

		if previousWord != "" {
			previousNode := graph.nodes[previousWord]
			currentNode := graph.nodes[word]
			previousNode.addNextWord(currentNode)
		}

		previousWord = word
	}
	return graph
}

func (g *BookGraph) wordWasAlreadyMapped(word string) bool {
	_, exists := g.nodes[word]
	return exists
}

type WordNode struct {
	word      string
	nextWords map[*WordNode]int
}

func newWordNode(word string) *WordNode {
	return &WordNode{
		word:      word,
		nextWords: make(map[*WordNode]int),
	}
}

func (n *WordNode) addNextWord(nextNode *WordNode) {
	if n.pointsTo(nextNode) {
		n.nextWords[nextNode]++
	} else {
		n.nextWords[nextNode] = 1
	}
}

func (n *WordNode) pointsTo(node *WordNode) bool {
	_, exists := n.nextWords[node]
	return exists
}
