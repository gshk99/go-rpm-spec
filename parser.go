package gorpmspec

import (
	"fmt"
	"strings"

	rpm "github.com/gshk99/gorpm"
)

func parseSpecfile(specfile string) (*Spec, error) {
	rc, err := rpm.ReadConfigFiles(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("reading RPM is failed, code: %d, err: %w", rc, err)
	}

	spec := rpm.SpecParse(specfile, 0)
	if spec == nil {
		return nil, fmt.Errorf("parsing specfile %s is failed", specfile)
	}
	defer spec.Free()

	preambule, err := parsePreambule(spec)
	if err != nil {
		return nil, err
	}

	sources, err := spec.Sources(true)
	if err != nil {
		return nil, err
	}

	patches, err := spec.Patches(true)
	if err != nil {
		return nil, err
	}

	pkgs, err := getPackges(spec)
	if err != nil {
		return nil, err
	}

	additiaonlFields, err := getAdditionalFields(spec)
	if err != nil {
		return nil, err
	}

	parsedSpec := &Spec{
		Preambule:      *preambule,
		Packages:       pkgs,
		Sources:        sources,
		Patches:        patches,
		URL:            additiaonlFields.URL,
		VCS:            additiaonlFields.VCS,
		BuildRequires:  additiaonlFields.BuildRequires,
		BuildConflicts: additiaonlFields.BuildConflicts,
	}

	return parsedSpec, nil
}

func parsePreambule(spec *rpm.Spec) (*Preambule, error) {
	header := spec.SourceHeader()
	if header == nil {
		return nil, fmt.Errorf("parsing header of specfile is failed")
	}

	preambule, err := getMandatoryPreambule(header)
	if err != nil {
		return nil, err
	}

	if err := getAdditionalPreambule(preambule, header); err != nil {
		return nil, err
	}

	return preambule, nil
}

func getMandatoryPreambule(header *rpm.Header) (*Preambule, error) {
	name, err := header.GetString(rpm.RPMTAG_NAME)
	if err != nil {
		return nil, err
	}

	summaries, err := header.GetStringMap(rpm.RPMTAG_HEADERI18NTABLE, rpm.RPMTAG_SUMMARY)
	if err != nil {
		return nil, err
	}

	license, err := header.GetString(rpm.RPMTAG_LICENSE)
	if err != nil {
		return nil, err
	}

	version, err := header.GetString(rpm.RPMTAG_VERSION)
	if err != nil {
		return nil, err
	}

	release, err := header.GetString(rpm.RPMTAG_RELEASE)
	if err != nil {
		return nil, err
	}

	descriptions, err := header.GetStringMap(rpm.RPMTAG_HEADERI18NTABLE, rpm.RPMTAG_DESCRIPTION)
	if err != nil {
		return nil, err
	}

	for key, value := range descriptions {
		descriptions[key] = strings.ReplaceAll(value, "\n", "")
	}

	preambule := &Preambule{
		Name:         name,
		Summaries:    summaries,
		License:      license,
		Version:      version,
		Release:      release,
		Descriptions: descriptions,
	}

	return preambule, nil
}

func getAdditionalFields(spec *rpm.Spec) (struct {
	URL, VCS                      string
	BuildRequires, BuildConflicts []Dependency
}, error) {

	result := struct {
		URL, VCS                      string
		BuildRequires, BuildConflicts []Dependency
	}{}

	header := spec.SourceHeader()
	if header == nil {
		return result, fmt.Errorf("parsing header of specfile is failed")
	}

	if header.IsEntry(rpm.RPMTAG_URL) {
		url, err := header.GetString(rpm.RPMTAG_URL)
		if err != nil {
			return result, err
		}

		result.URL = url
	}

	if header.IsEntry(rpm.RPMTAG_VCS) {
		vcs, err := header.GetString(rpm.RPMTAG_VCS)
		if err != nil {
			return result, err
		}

		result.VCS = vcs
	}

	buildDeps, err := header.GetDependencies(rpm.RPMTAG_REQUIRENAME, rpm.RPMTAG_REQUIREVERSION, rpm.RPMTAG_REQUIREFLAGS)
	if err != nil {
		return result, err
	}
	result.BuildRequires = depsRawToDependency(buildDeps)

	buildConflicts, err := header.GetDependencies(rpm.RPMTAG_CONFLICTNAME, rpm.RPMTAG_CONFLICTVERSION, rpm.RPMTAG_CONFLICTFLAGS)
	if err != nil {
		return result, err
	}
	result.BuildConflicts = depsRawToDependency(buildConflicts)

	return result, nil
}

func getAdditionalPreambule(preambule *Preambule, header *rpm.Header) error {
	if header.IsEntry(rpm.RPMTAG_EPOCHNUM) {
		preambule.Epoch = int(header.GetNumber(rpm.RPMTAG_EPOCHNUM))
	}

	if header.IsEntry(rpm.RPMTAG_BUILDARCHS) {
		buildArches, err := header.GetStringArray(rpm.RPMTAG_BUILDARCHS)
		if err != nil {
			return err
		}

		preambule.BuildArchs = buildArches
	}

	if header.IsEntry(rpm.RPMTAG_EXCLUDEARCH) {
		excludeArche, err := header.GetStringArray(rpm.RPMTAG_EXCLUDEARCH)
		if err != nil {
			return err
		}

		preambule.BuildArchs = excludeArche
	}

	if header.IsEntry(rpm.RPMTAG_EXCLUSIVEARCH) {
		exclusiveArch, err := header.GetStringArray(rpm.RPMTAG_EXCLUSIVEARCH)
		if err != nil {
			return err
		}

		preambule.ExclusiveArch = exclusiveArch
	}

	if header.IsEntry(rpm.RPMTAG_GROUP) {
		group, err := header.GetString(rpm.RPMTAG_GROUP)
		if err != nil {
			return err
		}

		preambule.Group = group
	}

	return nil
}

func getPackges(spec *rpm.Spec) (map[string]Packages, error) {
	headers := spec.GetPackagesHeaders()

	packages := make(map[string]Packages)

	for _, header := range headers {
		preambule, err := getMandatoryPreambule(header)
		if err != nil {
			return nil, err
		}

		err = getAdditionalPreambule(preambule, header)
		if err != nil {
			return nil, err
		}

		dependencies, err := header.GetDependencies(rpm.RPMTAG_REQUIRENAME, rpm.RPMTAG_REQUIREVERSION, rpm.RPMTAG_REQUIREFLAGS)
		if err != nil {
			return nil, err
		}

		conflicts, err := header.GetDependencies(rpm.RPMTAG_CONFLICTNAME, rpm.RPMTAG_CONFLICTVERSION, rpm.RPMTAG_CONFLICTFLAGS)
		if err != nil {
			return nil, err
		}

		provides, err := header.GetDependencies(rpm.RPMTAG_PROVIDENAME, rpm.RPMTAG_PROVIDEVERSION, rpm.RPMTAG_PROVIDEFLAGS)
		if err != nil {
			return nil, err
		}

		obsoletes, err := header.GetDependencies(rpm.RPMTAG_OBSOLETENAME, rpm.RPMTAG_OBSOLETEVERSION, rpm.RPMTAG_OBSOLETEFLAGS)
		if err != nil {
			return nil, err
		}

		recommends, err := header.GetDependencies(rpm.RPMTAG_RECOMMENDNAME, rpm.RPMTAG_RECOMMENDVERSION, rpm.RPMTAG_RECOMMENDFLAGS)
		if err != nil {
			return nil, err
		}

		suggests, err := header.GetDependencies(rpm.RPMTAG_SUGGESTNAME, rpm.RPMTAG_SUGGESTVERSION, rpm.RPMTAG_SUGGESTFLAGS)
		if err != nil {
			return nil, err
		}

		enhances, err := header.GetDependencies(rpm.RPMTAG_ENHANCENAME, rpm.RPMTAG_ENHANCEVERSION, rpm.RPMTAG_ENHANCEFLAGS)
		if err != nil {
			return nil, err
		}

		pkg := Packages{
			Preambule:  *preambule,
			Requires:   depsRawToDependency(dependencies),
			Conflicts:  depsRawToDependency(conflicts),
			Provides:   depsRawToDependency(provides),
			Obsoletes:  depsRawToDependency(obsoletes),
			Recommends: depsRawToDependency(recommends),
			Suggests:   depsRawToDependency(suggests),
			Enhances:   depsRawToDependency(enhances),
		}

		packages[preambule.Name] = pkg
	}

	return packages, nil
}

func depsRawToDependency(raw []struct{ Name, Operator, Version string }) []Dependency {
	deps := make([]Dependency, 0, len(raw))
	for _, dep := range raw {
		deps = append(deps, Dependency(dep))
	}

	return deps
}
