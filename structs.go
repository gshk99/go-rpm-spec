package gorpmspec

import "fmt"

type Spec struct {
	Macroses
	Preambule
	URL            string
	VCS            string
	Sources        map[int]string
	Patches        map[int]string
	Packages       map[string]Packages
	BuildRequires  []Dependency
	BuildConflicts []Dependency
}

type Macroses struct {
	Defines map[string]string
	Globals map[string]string
}

type Preambule struct {
	Name      string
	Summaries map[string]string

	Group string

	License string
	Epoch   int
	Version string
	Release string

	BuildArchs    []string
	ExcludeArch   []string
	ExclusiveArch []string

	Descriptions map[string]string
}

func (pre *Preambule) GetDeafaultSummary() string {
	return pre.getSummary("C")
}

func (pre *Preambule) GetLanguageSummary(lang string) string {
	return pre.getSummary(lang)
}

func (pre *Preambule) getSummary(lang string) string {
	value, exist := pre.Summaries["C"]
	if exist {
		return value
	}

	return ""
}

type Packages struct {
	Preambule
	Requires    []Dependency
	Provides    []Dependency
	Obsoletes   []Dependency
	Conflicts   []Dependency
	Recommends  []Dependency
	Suggests    []Dependency
	Supplements []Dependency
	Enhances    []Dependency
}

type Dependency struct {
	Name     string
	Operator string
	Version  string
}

func (dep *Dependency) String() string {
	if dep.Version != "" {
		return fmt.Sprintf("%s %s %s", dep.Name, dep.Operator, dep.Version)
	}

	return dep.Name
}
