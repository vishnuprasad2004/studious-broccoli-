
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
)

func main() {
    // Load kubeconfig
    rules := clientcmd.NewDefaultClientConfigLoadingRules()

    rawConfig, err := rules.Load()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Current context:", rawConfig.CurrentContext)

    // Build connection configuration
    config := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
        rules,
        &clientcmd.ConfigOverrides{},
    )

    restConfig, err := config.ClientConfig()
    if err != nil {
        log.Fatal(err)
    }

    // Create Kubernetes client
    clientset, err := kubernetes.NewForConfig(restConfig)
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancel()

    // List namespaces
    namespaces, err := clientset.CoreV1().
        Namespaces().
        List(ctx, metav1.ListOptions{})

    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("\nNamespaces:")

    for _, ns := range namespaces.Items {
        fmt.Println(" -", ns.Name)
    }

    // List tester pods
    pods, err := clientset.CoreV1().
        Pods("argus-test").
        List(ctx, metav1.ListOptions{})

    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("\nPods:")

    for _, pod := range pods.Items {
        fmt.Printf(
            "%s | %s\n",
            pod.Name,
            pod.Status.Phase,
        )

        for _, container := range pod.Status.ContainerStatuses {
            fmt.Printf(
                "  Container: %s | Ready: %t | Restarts: %d\n",
                container.Name,
                container.Ready,
                container.RestartCount,
            )
        }
    }
}
