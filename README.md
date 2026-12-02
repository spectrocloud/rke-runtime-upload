# rke-runtime-upload

Packages the RKE2 runtime (containerd, runc, crictl) from the Rancher hardened
images and uploads it to S3, one object set per architecture.

Published layout, consumed by the spectro-image-builder packer var files:

```
<KUBERNETES_VERSION>/k8s-runtime/<arch>/
  containerd-linux-<arch>.tar.gz            bin/containerd, bin/containerd-shim-runc-v2, bin/ctr
  containerd-linux-<arch>.tar.gz.sha256sum
  containerd.service
  containerd.service.sha256sum
  runc
  runc.sha256sum
  crictl
  crictl.sha256sum
```

kubelet and kubectl are not published. Image builds install them from the
spectro apt repositories.

## Build

Build once per architecture with `--platform`. The `rancher/hardened-*` images
are multi-arch, so the platform selects the matching binaries, and the uploader
is compiled for the same platform.

```
docker build --platform linux/arm64 \
  --build-arg CONTAINERD_VERSION=v2.3.7-k3s1-build20261126 \
  --build-arg CRICTL_VERSION=v1.37.0-build20261126 \
  --build-arg RUNC_VERSION=v1.4.3-build20261110 \
  -t rke-runtime-upload:arm64 -f dockerfile.v2 .
```

## Run

```
docker run --rm \
  --env AWS_ACCESS_KEY_ID=<access key> \
  --env AWS_SECRET_ACCESS_KEY=<secret key> \
  --env AWS_BUCKET_NAME=spectro-rke \
  --env AWS_REGION=us-west-1 \
  --env KUBERNETES_VERSION=v1.36.6-rke2r1-build20261029 \
  --env ARCH=arm64 \
  rke-runtime-upload:arm64
```

`ARCH` must match the platform the image was built for. The uploader refuses
to run without it so two architectures can never overwrite each other.

The `build-rke-binaries` workflow in spectro-image-builder drives this for
both architectures on native runners.

`dockerfile` is the legacy containerd v1 variant and is unchanged.
