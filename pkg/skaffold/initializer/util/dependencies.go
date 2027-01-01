package util

// Dependency Type for generic
type Dependency struct {
	Name         string
	DependsOn    []string
	Reference    *any
	Dependencies []Dependency
}

// BuildDependencyTree Constructs a tree of dependencies from a flat list by organizing dependencies into hierarchical relationships.
func BuildDependencyTree(dependencies []Dependency) []Dependency {
	deploymentMap := make(map[string]*Dependency)
	visited := make(map[string]bool) // For cycle detection

	// Populate the map with pointers to each deployment
	for i := range dependencies {
		deploymentMap[dependencies[i].Name] = &dependencies[i]
	}

	topLevelDeps := make([]Dependency, 0)

	// Recursive function to attach dependencies
	var buildTree func(*Dependency)
	buildTree = func(dep *Dependency) {
		if visited[dep.Name] {
			return // Prevent cycles or duplicate processing
		}
		visited[dep.Name] = true

		for _, parentName := range dep.DependsOn {
			if parent, exists := deploymentMap[parentName]; exists {
				parent.Dependencies = append(parent.Dependencies, *dep)
				buildTree(parent) // Recursively handle parent dependencies
			}
		}
	}

	// Identify top-level nodes and build their trees
	var topLevelDeployments []Dependency

	for i := range dependencies {
		if len(dependencies[i].DependsOn) == 0 {
			topLevelDeployments = append(topLevelDeployments, dependencies[i])
		} else {
			buildTree(&dependencies[i])
		}
	}

	return topLevelDeps
}
