package scenario

// @spec-link [[module_hardware_catalogue]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
)

// ReadRaw reads a document other than a scenario (a hardware model file)
// under the reader's rules (Read) and gives it as the registry reads a
// parameter block: every value with its line. A key that is not a scalar is
// refused.
func ReadRaw(data []byte) (registry.Raw, error) {
	n, err := Read(data)
	if err != nil {
		return registry.Raw{}, err
	}
	return rawOf(n)
}

func rawOf(n *Node) (registry.Raw, error) {
	r := registry.Raw{Kind: rawKind(n), Text: n.Value, Line: n.Line}
	switch n.Kind {
	case SequenceNode:
		for _, c := range n.Content {
			item, err := rawOf(c)
			if err != nil {
				return registry.Raw{}, err
			}
			r.Items = append(r.Items, item)
		}
	case MappingNode:
		r.Fields = map[string]registry.Raw{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind != ScalarNode {
				return registry.Raw{}, fmt.Errorf("line %d: %s: a key is a name, not a %s", k.Line, k.Path(), k.Kind)
			}
			v, err := rawOf(n.Content[i+1])
			if err != nil {
				return registry.Raw{}, err
			}
			r.Fields[k.Value] = v
		}
	}
	return r, nil
}
