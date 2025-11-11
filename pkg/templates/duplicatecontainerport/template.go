package duplicatecontainerport

import (
    "fmt"
    "strings"

    "golang.stackrox.io/kube-linter/pkg/check"
    "golang.stackrox.io/kube-linter/pkg/config"
    "golang.stackrox.io/kube-linter/pkg/diagnostic"
    "golang.stackrox.io/kube-linter/pkg/objectkinds"
    "golang.stackrox.io/kube-linter/pkg/templates"
    "golang.stackrox.io/kube-linter/pkg/templates/util"
    v1 "k8s.io/api/core/v1"
)

const templateKey = "duplicate-container-port"

// CheckDuplicateContainerPorts flags duplicates when EITHER the containerPort matches a prior entry
// OR the name matches a prior entry (case-insensitive). Protocol is ignored.
func CheckDuplicateContainerPorts(container *v1.Container) []diagnostic.Diagnostic {
    var results []diagnostic.Diagnostic

    portCounts := map[int32]int{}
    nameCounts := map[string]int{}

    for _, p := range container.Ports {
        lcName := strings.ToLower(strings.TrimSpace(p.Name))

        portCounts[p.ContainerPort]++
        nameCounts[lcName]++

        dupPort := portCounts[p.ContainerPort] == 2
        dupName := lcName != "" && nameCounts[lcName] == 2

        if !(dupPort || dupName) {
            continue
        }

        // Build a single, clear reason. If both duplicate on the same entry, mention both.
        var reason string
        switch {
        case dupPort && dupName:
            reason = fmt.Sprintf("port %d and name %q", p.ContainerPort, p.Name)
        case dupPort:
            reason = fmt.Sprintf("port %d", p.ContainerPort)
        default: // dupName only
            reason = fmt.Sprintf("name %q", p.Name)
        }

        results = append(results, diagnostic.Diagnostic{
            Message: fmt.Sprintf(
                "Duplicate container %s in container %q found",
                reason,
                container.Name,
            ),
        })
    }
    return results
}

func init() {
    templates.Register(check.Template{
        HumanName:   "Duplicate Container Ports",
        Key:         templateKey,
        Description: "Flag duplicate containerPort entries inside the same container when either port OR name repeats (protocol ignored)",
        SupportedObjectKinds: config.ObjectKindsDesc{
            ObjectKinds: []string{objectkinds.DeploymentLike},
        },
        Parameters:             nil,
        ParseAndValidateParams: func(in map[string]interface{}) (interface{}, error) { return nil, nil },
        Instantiate: func(_ interface{}) (check.Func, error) {
            return util.PerContainerCheck(func(container *v1.Container) []diagnostic.Diagnostic {
                return CheckDuplicateContainerPorts(container)
            }), nil
        },
    })
}