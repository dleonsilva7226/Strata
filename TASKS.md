# Strata — full project checklist

## Phase 1 — Identity service
- [X] `go mod init github.com/<username>/strata`
- [X] Folder structure: `cmd/driver/main.go`, `pkg/driver/identity.go`
- [X] `main.go` reads `CSI_ENDPOINT`, binds gRPC listener to Unix socket
- [X] `identity.go`: write IdentityServer struct + GetPluginInfo + Probe (+ GetPluginCapabilities comes free via UnimplementedIdentityServer)
- [X] `main.go` — create grpc.Server, register your IdentityServer, call Serve(listener)
- [X] Run it, test with ~grpcurl~ (Didn't work and used testclient)

## Phase 2 — Node plugin (logic only, no deployment yet)
- [ ] `pkg/driver/node.go`
- [ ] Implement `NodePublishVolume` (hostpath: bind-mount/create a local directory at target_path)
- [ ] Implement `NodeUnpublishVolume` (undo the above)
- [ ] Implement `NodeGetCapabilities`
- [ ] Test manually with `grpcurl`

## Phase 3 — Containerize + deploy Node plugin
- [ ] Write `Dockerfile`, build image
- [ ] Write DaemonSet manifest
- [ ] Add `node-driver-registrar` sidecar to the manifest
- [ ] Deploy to Minikube
- [ ] Confirm kubelet registration (check node plugin registration dir / logs)

## Phase 4 — Controller plugin
- [ ] `pkg/driver/controller.go`
- [ ] Implement `CreateVolume` (hostpath: create local directory as the volume)
- [ ] Implement `DeleteVolume`
- [ ] Implement `ControllerGetCapabilities`
- [ ] Write StatefulSet manifest for Controller plugin
- [ ] Add `external-provisioner` sidecar to the manifest
- [ ] Deploy to Minikube

## Phase 5 — End-to-end provisioning
- [ ] Write StorageClass referencing your driver
- [ ] Create a PVC using that StorageClass
- [ ] Confirm `external-provisioner` calls `CreateVolume`
- [ ] Confirm pod using the PVC gets the volume mounted via `NodePublishVolume`
- [ ] Confirm volume cleanup on PVC delete (`DeleteVolume`)

## Phase 6 — Swap backend to AWS EBS
- [ ] Add AWS SDK dependency
- [ ] Implement `CreateVolume`/`DeleteVolume` against real EBS API
- [ ] Implement `ControllerPublishVolume`/`ControllerUnpublishVolume` (EBS attach/detach)
- [ ] Add `external-attacher` sidecar
- [ ] Update `NodeStageVolume`/`NodeUnstageVolume` for EBS device mounting (if needed)

## Phase 7 — Deploy to real EKS
- [ ] Set up EKS cluster
- [ ] IAM permissions for controller plugin (EBS API access)
- [ ] Deploy Controller (StatefulSet) + Node (DaemonSet) to EKS
- [ ] Create StorageClass + PVC, confirm real EBS volume provisioning end-to-end

## Ongoing (not phase-bound)
- [ ] README.md
- [ ] DESIGN.md — update as decisions are made
- [ ] Unit tests (optional, can add anytime)