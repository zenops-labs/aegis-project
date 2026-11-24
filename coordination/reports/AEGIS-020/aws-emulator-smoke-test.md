# AEGIS-020 — AWS Emulator smoke test

**Date:** 2026-11-24
**Agent:** initialization agent (G0)
**Product:** official AWS Emulator, `aws/aws-emulator`
**Version:** `v1.0.603` (latest at test time), `aws-emulator-aarch64.rpm` from `LTS/latest`
**Host:** macOS arm64, Apple M4, 16 GB; colima VM 4 CPU / 8 GiB; Docker server 29.5.2, arch aarch64
**Status:** Smoke test complete for the operations below. Not a fidelity study.

## 1. Build

The vendor publishes no container image, so the image was built from the documented Dockerfile pattern with the `aarch64` RPM for Apple Silicon.

```
FROM public.ecr.aws/amazonlinux/amazonlinux:2023-minimal
ADD https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/latest/aws-emulator-aarch64.rpm /tmp/aws-emulator.rpm
RUN rpm -i /tmp/aws-emulator.rpm && rm /tmp/aws-emulator.rpm \
    && mkdir -p /home/emulator && chown 1000 /home/emulator
USER 1000
ENV HOME=/home/emulator EMULATOR_BIND_ADDRESS=0.0.0.0
ENTRYPOINT ["aws-emulator"]
```

Result: build succeeded. The RPM URL returns HTTP 200.

## 2. Run

```
docker run -d --name emu-smoke --memory=2g --memory-swap=2g \
  -p 127.0.0.1:9297:9297 -p 127.0.0.1:9298-9318:9298-9318 \
  -e EMULATOR_TELEMETRY=off -e EMULATOR_LISTENER_PORT_RANGE=9298-9318 \
  aegis-aws-emulator:smoke -p 9297
```

Startup log (excerpt):

```
aws-emulator emulator starting
This emulator collects usage and error telemetry: disabled (via EMULATOR_TELEMETRY=off)
request authentication enabled, credentials_file=/home/emulator/.aws/emulator/9297/emulator_credentials
endpoint_url=https://127.0.0.1:9297  health_check_url=https://127.0.0.1:9297/__admin/health
ca_file=/home/emulator/.aws/emulator/9297/ca.pem
WARN the emulator listens on 0.0.0.0 … the ports it opens for resource endpoints … check no request signature
```

### Operational findings

| Finding | Detail |
| --- | --- |
| Custom bind mount fails | `-v $PWD/home:/home/emulator` produced `emulator serve failed: server I/O error: Permission denied (os error 13)` because the host directory was not writable by uid 1000. The documented pattern (`-e HOME="$HOME" -v "$HOME/.aws/emulator:$HOME/.aws/emulator"`) avoids this. |
| Telemetry must be disabled explicitly | on by default |
| Resource endpoints are unsigned | the vendor warns that ports opened for resource endpoints check no request signature. They must not be published beyond loopback. |

## 3. API surface

| Call | Result | Observation |
| --- | --- | --- |
| `GET /__admin/health` | **200** `ok` | health endpoint works |
| unsigned STS `GetCallerIdentity` | **403** `MissingAuthenticationToken` | request authentication is enforced on the main API surface |
| EC2 `CreateVpc` | **200** | returns a real-shaped VPC with `cidrBlock`, `dhcpOptionsId` |
| EC2 `CreateSubnet` | **200** | **contradicts the open issue `20261022T193451Z-ec2-createsubnet-stub.md`** — implemented in this build |
| EC2 `CreateSubnet` with unknown VPC | **400** `InvalidVpcID.NotFound` | validation runs before creation |
| EC2 `CreateSecurityGroup` | **200** | returns `groupId`, ARN |
| EKS `CreateCluster` | **200** | `version: 1.36`, `platformVersion: eks.4`, `status: CREATING`, `kubernetesNetworkConfig.serviceIpv4Cidr: 172.20.0.0/16`, `certificateAuthority: {}` |
| EKS `CreateNodegroup` | **200** | `status: CREATING`, `amiType: AL2023_x86_64_STANDARD` **even though `t4g.small` (arm64) was requested** — a fidelity gap |
| RDS `CreateDBInstance` | **200** | endpoint `0.0.0.0:<port>` in the configured listener range |
| PostgreSQL startup packet to the RDS endpoint | **real Postgres server** | replied `FATAL 28000 "no pg_hba.conf entry for host 0.0.0.0…"`, i.e. a genuine PostgreSQL instance is listening, and the auth path rejects this host |

## 4. Interpretation

The emulator is **further along than its own open-issue tracker suggests**. Control-plane object creation for VPC, subnets, security groups, EKS clusters, node groups and RDS instances all succeed today.

What that does **not** establish:

1. That a node group runs a kubelet, that any node joins the cluster, or that pods can be scheduled. `status: CREATING` is an object state, not a running cluster.
2. That the emulated cluster's Kubernetes API is complete. A known-open issue reports no OpenAPI discovery document, so `kubectl apply` with validation fails. Not re-tested here.
3. That IAM authorises anything. The emulator enables request authentication but is not an authorisation engine; a policy that would be denied in AWS may be accepted.
4. That the RDS auth path works. A real Postgres is listening, and it rejected the connection.
5. Anything about network fidelity, performance, or security. The vendor states the emulator is not for testing security.

## 5. Correction to an earlier conclusion

An earlier draft of `docs/research/EMULATOR_COVERAGE.md` concluded from the issue file that `CreateSubnet` was unimplemented and that a VPC topology could not be created locally. **That conclusion was wrong at the time of writing.** The issue file is a snapshot from 2026-10-22 against an older commit; the product ships multiple releases per day.

Lesson recorded in the research doc: an issue tracker entry, a changelog or a blog post is a *lead*. Only a call against the running product is evidence.

## 6. Reproduce

```bash
# build and start as above, then
docker exec emu-smoke sh -c 'cat /home/emulator/.aws/emulator/9297/emulator_credentials'
# sign requests with the emulator's own throwaway credentials; a 40-line SigV4
# helper using only the Python standard library was sufficient
```

The credentials shown by the emulator are throwaway loopback values and are deliberately not reproduced in this repository.

## 7. Cleanup

```bash
docker rm -f emu-smoke
docker image rm aegis-aws-emulator:smoke
```

All emulator state is in memory and is destroyed with the container.
