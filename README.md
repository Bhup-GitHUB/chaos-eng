# chaos-eng — a tiny Chaos Monkey for Kubernetes

A basic, working prototype of chaos engineering: a controller that kills a random pod on a
schedule, and a live readout that proves the service never went down while it happened.

The whole idea in one line: **the best way to survive failure is to fail on purpose, in small
controlled doses, while you're watching.** We don't wait for a 3 AM outage to find out if the
system heals. We kill a pod at 3 PM with coffee in hand and watch the success rate stay flat.

![design](design.png)

## The four moving parts

The diagram above is the whole system. It has four stages, and so does this repo.

**1. Injection.** `cmd/chaosmonkey` is a Go controller. On a timer it lists pods, picks one at
random, and deletes it. That's Chaos Monkey — node-level blast radius, the smallest rung of the
ladder.

**2. Safety.** The monkey only touches pods that opted in with the label
`chaos.bhupesh.dev/enabled: "true"`. The filter runs **server-side**, so a pod without the label is
never even in the list — it can't be picked by accident. It also defaults to `--dry-run=true`
(look, don't touch) and runs with RBAC that only allows `list` and `delete` on pods in one
namespace. Nothing else in your cluster is reachable.

**3. Production.** `cmd/webapp` is a tiny HTTP service, deployed with **3 replicas** behind a
Service. When the monkey kills a pod, the Deployment's ReplicaSet notices the count dropped and
schedules a replacement automatically. A healthy service barely notices.

**4. Observe.** `scripts/watch.sh` hammers the Service in a loop and prints a live success-rate %
and the running pod count. That success rate is the **steady state** — the number that has to stay
flat. If it dips when a pod dies, you just found a real weakness (bad readiness probe? not enough
replicas?) on a calm afternoon instead of during an incident.

## Layout

```
cmd/webapp/main.go          the target service ("/" + "/healthz")
cmd/chaosmonkey/main.go      the pod killer (opt-in label, dry-run, random victim)
infra/00-namespace.yaml      namespace: chaos-demo
infra/01-target-deployment   webapp x3, opted-in label, readiness probe
infra/02-target-service      ClusterIP in front of the pods
infra/03-rbac.yaml           least-privilege: list/delete pods, one namespace
infra/04-chaosmonkey.yaml    the controller, running live (dry-run=false)
scripts/setup.sh             kind up -> build -> load -> apply
scripts/watch.sh             the live success-rate watcher
```

## Run it

Needs `docker`, `kind`, and `kubectl`.

```bash
bash scripts/setup.sh
```

Then, in two terminals:

```bash
bash scripts/watch.sh                              # the flat line
kubectl logs -n chaos-demo deploy/chaosmonkey -f    # the monkey at work
```

Every 60s you'll see `killing pod ...` in the logs, the watcher's pod count dip **3 -> 2 -> 3**,
and the success rate **not move**. That flat line, while infrastructure is dying underneath it, is
the point. It's proof, not a promise.

## The safety switch

The controller ships safe. To watch without deleting anything, flip dry-run back on in
`infra/04-chaosmonkey.yaml`:

```yaml
args:
  - --dry-run=true
```

It'll log the pod it *would have* killed and touch nothing.

### Flags

| Flag | Default | What it does |
|---|---|---|
| `--namespace` | `chaos-demo` | the namespace to run in |
| `--interval` | `60s` | how often to pick a victim |
| `--dry-run` | `true` | log the victim instead of deleting it |
| `--min-alive` | `1` | never kill if it would drop below this many running pods |

`--min-alive` is the second guardrail: even with the label and dry-run off, the monkey holds fire
if killing one more would take the service under the floor. Blast radius, capped.

## What it deliberately doesn't do

This is the toy version — one instance at a time. The grown-up tools add an automated abort wired
to business metrics (kill the experiment the moment real users are hurt) and climb the blast-radius
ladder to zones and whole regions. Master killing one pod quietly first; earn the next rung.
