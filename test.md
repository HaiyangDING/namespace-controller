# Test

Record how the test is done.

* Test 1: network policy should be created after the namespace is deployed automatically.
* Test 2: Once a new resource is added to a `namespaceclass`, the resource should be deployed to managed namespace automatically.
* Test 3: Once a namespace switchese from one namespaceclass to another, resources should be updated too.

```bash
# make sure the controller pod is running
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~$ mk -nkube-system get pod | grep namespace
namespaceclass-controller-864c98d6b9-kkznc   1/1     Running   0               5h42m

# create the namespace class; check content in the code repo
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~$ cd go/src/namespace-controller/
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk apply -f test/nsc-int-network.yaml
namespaceclass.platform.akuity.io/internal-network created
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk apply -f test/nsc-pub-network.yaml
namespaceclass.platform.akuity.io/public-network created
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get ns
NAME              STATUS   AGE
default           Active   31d
gpu-operator      Active   31d
kube-node-lease   Active   31d
kube-public       Active   31d
kube-system       Active   31d

# create new namespaces
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk apply -f test/ns-internal.yaml
namespace/test-ns-internal-net created
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk apply -f test/ns-public.yaml
namespace/test-ns-public-net created

# namespaces created
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get ns
NAME                   STATUS   AGE
default                Active   31d
gpu-operator           Active   31d
kube-node-lease        Active   31d
kube-public            Active   31d
kube-system            Active   31d
test-ns-internal-net   Active   13s
test-ns-public-net     Active   6s

# Test 1-1: network policy is added correctly
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk -n test-ns-internal-net get netpol
NAME                  POD-SELECTOR   AGE
allow-internal-only   <none>         23s

# Test 1-2: network policy is added correctly
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk -n test-ns-public-net get netpol
NAME                  POD-SELECTOR   AGE
allow-public-egress   <none>         29s

# Test 2: add a new configmap to nsclass: internal-network, this cm should be deployed in ns: test-ns-internal-net automatically

# no test cm available
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk -n test-ns-internal-net get cm
NAME               DATA   AGE
kube-root-ca.crt   1      46s

# update namespaceclass
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ cat test/nsc-int-network.yaml
apiVersion: platform.akuity.io/v1alpha1
kind: NamespaceClass
metadata:
  name: internal-network
spec:
  resources:
    - apiVersion: networking.k8s.io/v1
      kind: NetworkPolicy
      metadata:
        name: allow-internal-only
      spec:
        podSelector: {}               # all pods in the namespace
        policyTypes:
          - Ingress
          - Egress
        ingress:
          - from:
              - podSelector: {}      # allow ingress only from pods in the same namespace
        egress:
          - to:
              - podSelector: {}      # allow egress only to pods in the same namespace
    - apiVersion: v1
      kind: ConfigMap
      metadata:
        name: internal-network-configmap
      data:
        mode: "internal"
        description: "Config for internal network policy"

minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk apply -f test/nsc-int-network.yaml
namespaceclass.platform.akuity.io/internal-network configured

# check cm again, the internal-network-configmap is there
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk -n test-ns-internal-net get cm
NAME                         DATA   AGE
internal-network-configmap   2      5s
kube-root-ca.crt             1      105s

# Test 3: change namespaceclass for a namespace (change ns test-ns-public-net's nsc from public-network to internal-network)
# Check status
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get ns test-ns-public-net --show-labels
NAME                 STATUS   AGE   LABELS
test-ns-public-net   Active   60m   kubernetes.io/metadata.name=test-ns-public-net,namespaceclass.platform.akuity.io/name=public-network
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get netpol -n test-ns-public-net
NAME                  POD-SELECTOR   AGE
allow-public-egress   <none>         60m
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get cm -n test-ns-public-net
NAME               DATA   AGE
kube-root-ca.crt   1      60m

# change namespaceclass
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk label namespace test-ns-public-net namespaceclass.platform.akuity.io/name=internal-network
error: 'namespaceclass.platform.akuity.io/name' already has a value (public-network), and --overwrite is false
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk label namespace test-ns-public-net namespaceclass.platform.akuity.io/name=internal-network --overwrite
namespace/test-ns-public-net labeled
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get cm -n test-ns-public-net
NAME                         DATA   AGE
internal-network-configmap   2      9s
kube-root-ca.crt             1      63m
minikube-user@iZmj7178nwsb9cimbsy7ekZ:~/go/src/namespace-controller$ mk get netpol -n test-ns-public-net
NAME                  POD-SELECTOR   AGE
allow-internal-only   <none>         14s
```

## Appendix

```bash
# switch to minikube env
eval $(minikube -p minikube docker-env)

# build image
docker build -t namespaceclass-controller:dev .

# update pod
mk -n kube-system rollout restart deploy/namespaceclass-controller
```