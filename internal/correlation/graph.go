package correlation

import (
	"os"

	"gopkg.in/yaml.v3"
)


type ServiceGraph struct {
	nodes map[string]ServiceNode
}

type yamlServiceConfig struct {
	Services map[string]struct {
		DependsOn []string `yaml:"depends_on"`
	} `yaml:"services"`
}

func LoadGraph(path string) (*ServiceGraph, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg yamlServiceConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	g := &ServiceGraph{nodes: make(map[string]ServiceNode)}

	for service, conf := range cfg.Services {
		g.nodes[service] = ServiceNode{
			DependsOn:    conf.DependsOn,
			DependedOnBy: []string{},
		}
	}

	for service, node := range g.nodes {
		for _, dep := range node.DependsOn {
			if depNode, ok := g.nodes[dep]; ok {
				depNode.DependedOnBy = append(depNode.DependedOnBy, service)
				g.nodes[dep] = depNode
			}
		}
	}

	return g, nil
}

func (g *ServiceGraph) AffectedSubgraph(service string) map[string]ServiceNode {
	result := make(map[string]ServiceNode)

	node, ok := g.nodes[service]
	if !ok {
		return result
	}
	result[service] = node

	for _, dep := range node.DependsOn {
		if depNode, ok := g.nodes[dep]; ok {
			result[dep] = depNode
		}
	}
	for _, dependent := range node.DependedOnBy {
		if dNode, ok := g.nodes[dependent]; ok {
			result[dependent] = dNode
		}
	}

	return result
}

func (g *ServiceGraph) ServicesInBlastRadius(service string) map[string]bool {
	result := map[string]bool{service: true}

	node, ok := g.nodes[service]
	if !ok {
		return result
	}

	for _, dep := range node.DependsOn {
		result[dep] = true
	}
	return result
}