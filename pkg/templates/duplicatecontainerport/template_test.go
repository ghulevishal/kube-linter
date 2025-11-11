package duplicatecontainerport

import (
    "testing"
    v1 "k8s.io/api/core/v1"
)

func TestDuplicateByPort_IgnoresName(t *testing.T) {
    c := &v1.Container{
        Name: "app",
        Ports: []v1.ContainerPort{
            {Name: "http",   ContainerPort: 8080},
            {Name: "vishal", ContainerPort: 8080}, // duplicate by same port
        },
    }
    diags := CheckDuplicateContainerPorts(c)
    if len(diags) != 1 {
        t.Fatalf("expected 1 diagnostic, got %d: %#v", len(diags), diags)
    }
}

func TestDuplicateByName_IgnoresProtocolAndPortDiffers(t *testing.T) {
    c := &v1.Container{
        Name: "app",
        Ports: []v1.ContainerPort{
            {Name: "http", ContainerPort: 8080, Protocol: v1.ProtocolTCP},
            {Name: "http", ContainerPort: 9090, Protocol: v1.ProtocolUDP}, // duplicate by same name
        },
    }
    diags := CheckDuplicateContainerPorts(c)
    if len(diags) != 1 {
        t.Fatalf("expected 1 diagnostic, got %d: %#v", len(diags), diags)
    }
}

func TestNoDuplicate_DifferentPortAndDifferentName(t *testing.T) {
    c := &v1.Container{
        Name: "app",
        Ports: []v1.ContainerPort{
            {Name: "http",    ContainerPort: 8080},
            {Name: "metrics", ContainerPort: 9090},
        },
    }
    diags := CheckDuplicateContainerPorts(c)
    if len(diags) != 0 {
        t.Fatalf("expected 0 diagnostics, got %d: %#v", len(diags), diags)
    }
}

func TestDuplicateByName_IsCaseInsensitive(t *testing.T) {
    c := &v1.Container{
        Name: "app",
        Ports: []v1.ContainerPort{
            {Name: "HTTP", ContainerPort: 8080},
            {Name: "http", ContainerPort: 9090}, // same name different case
        },
    }
    diags := CheckDuplicateContainerPorts(c)
    if len(diags) != 1 {
        t.Fatalf("expected 1 diagnostic, got %d: %#v", len(diags), diags)
    }
}