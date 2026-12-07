import { useState, useEffect } from 'react'
import { Copy, Check, ChevronDown, ChevronRight, BookOpen, ExternalLink } from 'lucide-react'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { cn } from '@/lib/utils'

const STORAGE_KEY = 'rune_k8s_guide_state'

interface StepDone {
  [key: string]: boolean
}

interface StepProps {
  id: string
  number: number
  title: string
  description?: string
  children: React.ReactNode
  done: boolean
  onToggle: (id: string) => void
}

function CodeBlock({ code }: { code: string }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    await navigator.clipboard.writeText(code.trim())
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }
  return (
    <div className="relative group rounded-md bg-zinc-950 dark:bg-zinc-900 border border-zinc-800">
      <pre className="text-xs font-mono text-zinc-300 px-4 py-3 overflow-x-auto leading-relaxed whitespace-pre">
        {code.trim()}
      </pre>
      <button
        onClick={copy}
        className="absolute top-2 right-2 p-1.5 rounded opacity-0 group-hover:opacity-100 transition-opacity bg-zinc-800 hover:bg-zinc-700 text-zinc-400 hover:text-zinc-200"
      >
        {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
      </button>
    </div>
  )
}

function InlineCode({ children }: { children: string }) {
  return (
    <code className="font-mono text-xs bg-muted px-1.5 py-0.5 rounded text-foreground">
      {children}
    </code>
  )
}

function Step({ id, number, title, description, children, done, onToggle }: StepProps) {
  return (
    <div className={cn(
      'relative flex gap-4 pb-6 last:pb-0',
    )}>
      {/* Connector line */}
      <div className="flex flex-col items-center shrink-0">
        <button
          onClick={() => onToggle(id)}
          className={cn(
            'h-7 w-7 rounded-full border-2 flex items-center justify-center text-xs font-bold shrink-0 transition-all duration-150 cursor-pointer',
            done
              ? 'border-emerald-500 bg-emerald-500 text-white'
              : 'border-border bg-background text-muted-foreground hover:border-muted-foreground',
          )}
        >
          {done ? <Check className="h-3.5 w-3.5" /> : number}
        </button>
        <div className="w-px flex-1 bg-border mt-2 last:hidden" />
      </div>

      {/* Content */}
      <div className="flex-1 min-w-0 space-y-2 pt-0.5">
        <div className="flex items-center gap-2">
          <span className={cn('text-sm font-semibold', done && 'text-muted-foreground line-through')}>{title}</span>
          {done && <span className="text-[10px] text-emerald-600 dark:text-emerald-400 font-medium">Done</span>}
        </div>
        {description && (
          <p className="text-xs text-muted-foreground leading-relaxed">{description}</p>
        )}
        {!done && <div className="space-y-2.5">{children}</div>}
        {done && (
          <button
            onClick={() => onToggle(id)}
            className="text-[11px] text-muted-foreground hover:text-foreground underline-offset-2 hover:underline transition-colors"
          >
            Mark incomplete
          </button>
        )}
      </div>
    </div>
  )
}

interface GuideTabProps {
  steps: StepDone
  onToggle: (id: string) => void
}

function QuickStartTab({ steps, onToggle }: GuideTabProps) {
  return (
    <div className="space-y-0 pt-4">
      <Step id="qs-token" number={1} title="Create an operator token" done={!!steps['qs-token']} onToggle={onToggle}
        description="Go to the Tokens tab and create a token with read access to the namespaces the operator should sync. Copy the token value — you'll need it in the next step.">
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border">
          In the <strong>Tokens</strong> view → <strong>Add Token</strong> → give it read + rotate permissions on the target namespace → copy the <InlineCode>rnk_…</InlineCode> value.
        </div>
      </Step>

      <Step id="qs-deploy" number={2} title="Run the setup script" done={!!steps['qs-deploy']} onToggle={onToggle}
        description="From the rune repo root, run the one-shot setup script. It will prompt for your server URL and token, then deploy the operator into your cluster.">
        <CodeBlock code="bash config/operator/setup.sh" />
      </Step>

      <Step id="qs-verify" number={3} title="Verify the rollout" done={!!steps['qs-verify']} onToggle={onToggle}
        description="Wait for the operator pod to become ready.">
        <CodeBlock code="kubectl rollout status deployment/rune-operator -n rune-system" />
      </Step>

      <Step id="qs-mapping" number={4} title="Create a mapping" done={!!steps['qs-mapping']} onToggle={onToggle}
        description="Click New Mapping above, choose a Rune namespace, and set the target Kubernetes secret. The operator will start syncing within its first poll interval.">
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border">
          Once a mapping exists, the operator reads secrets from your Rune namespace and writes them as a native <InlineCode>Secret</InlineCode> in the target Kubernetes namespace.
        </div>
      </Step>
    </div>
  )
}

function KindTab({ steps, onToggle }: GuideTabProps) {
  return (
    <div className="space-y-0 pt-4">
      <Step id="kind-prereqs" number={1} title="Install prerequisites" done={!!steps['kind-prereqs']} onToggle={onToggle}
        description="You need Docker Desktop, Kind, and kubectl. Install them if you haven't already.">
        <CodeBlock code={`# macOS
brew install kind kubectl

# Linux
curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.23.0/kind-linux-amd64
chmod +x ./kind && sudo mv ./kind /usr/local/bin/kind`} />
        <p className="text-xs text-muted-foreground">Then verify: <InlineCode>kubectl version --client</InlineCode></p>
      </Step>

      <Step id="kind-cluster" number={2} title="Create a Kind cluster" done={!!steps['kind-cluster']} onToggle={onToggle}
        description="Spin up a local Kubernetes cluster inside Docker. This takes about 30 seconds.">
        <CodeBlock code={`kind create cluster --name rune-dev
kubectl cluster-info --context kind-rune-dev`} />
      </Step>

      <Step id="kind-token" number={3} title="Create an operator token in Rune" done={!!steps['kind-token']} onToggle={onToggle}
        description="In the Tokens view, create a token with read access to the namespaces you want to sync. Copy the rnk_… value.">
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border">
          The operator authenticates to your Rune server using this token. Scope it to only the namespaces it needs.
        </div>
      </Step>

      <Step id="kind-url" number={4} title="Determine the Rune server URL" done={!!steps['kind-url']} onToggle={onToggle}
        description="Kind containers can't reach localhost on your host. Use host.docker.internal instead (macOS) or your host bridge IP (Linux).">
        <CodeBlock code={`# macOS — Kind supports this natively:
RUNE_SERVER="http://host.docker.internal:2710"

# Linux — find the bridge IP:
ip route | grep docker0 | awk '{print $9}'
# → e.g. 172.17.0.1
RUNE_SERVER="http://172.17.0.1:2710"`} />
        <p className="text-xs text-muted-foreground">Verify connectivity from inside the cluster:</p>
        <CodeBlock code={`kubectl run curl-test --image=curlimages/curl --rm -it --restart=Never -- \\
  curl -s $RUNE_SERVER/status`} />
        <p className="text-xs text-muted-foreground">You should see <InlineCode>{"\"sealed\":false"}</InlineCode> (or true if sealed).</p>
      </Step>

      <Step id="kind-deploy" number={5} title="Deploy the operator" done={!!steps['kind-deploy']} onToggle={onToggle}
        description="Create the rune-system namespace, store your credentials as a Secret, then apply the operator manifest.">
        <CodeBlock code={`kubectl create namespace rune-system

kubectl create secret generic rune-operator-credentials \\
  -n rune-system \\
  --from-literal=RUNE_SERVER="http://host.docker.internal:2710" \\
  --from-literal=RUNE_TOKEN="rnk_<your-token>"

kubectl apply -f config/operator/deploy.yaml`} />
      </Step>

      <Step id="kind-verify" number={6} title="Verify the rollout" done={!!steps['kind-verify']} onToggle={onToggle}
        description="Wait for the operator to become ready, then tail its logs.">
        <CodeBlock code={`kubectl rollout status deployment/rune-operator -n rune-system
kubectl logs -n rune-system -l app=rune-operator -f`} />
        <p className="text-xs text-muted-foreground">Expected log line: <InlineCode>rune-operator started</InlineCode></p>
      </Step>

      <Step id="kind-mapping" number={7} title="Create a mapping and verify sync" done={!!steps['kind-mapping']} onToggle={onToggle}
        description="Create a mapping above, then confirm the Kubernetes Secret was written.">
        <CodeBlock code={`# After creating a mapping in the UI:
kubectl get secret <target-secret-name> -n <target-k8s-ns>

# Inspect the values (they are base64-encoded):
kubectl get secret <target-secret-name> -n <target-k8s-ns> \\
  -o jsonpath='{.data}' | jq 'to_entries[] | {(.key): (.value | @base64d)}'`} />
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-amber-500/10 border border-amber-500/20">
          <strong>Key name note:</strong> The operator replaces <InlineCode>/</InlineCode> with <InlineCode>_</InlineCode> in key names. <InlineCode>db/password</InlineCode> becomes <InlineCode>db_password</InlineCode> in the Kubernetes Secret.
        </div>
      </Step>
    </div>
  )
}

function EKSTab({ steps, onToggle }: GuideTabProps) {
  return (
    <div className="space-y-0 pt-4">
      <Step id="eks-prereqs" number={1} title="Prerequisites" done={!!steps['eks-prereqs']} onToggle={onToggle}
        description="You need the AWS CLI, eksctl, and kubectl configured for your cluster, plus a running Rune server reachable from the cluster.">
        <CodeBlock code={`# Connect kubectl to your EKS cluster:
aws eks update-kubeconfig \\
  --name <your-cluster-name> \\
  --region <your-region>

kubectl get nodes`} />
      </Step>

      <Step id="eks-image" number={2} title="Confirm the operator image is reachable" done={!!steps['eks-image']} onToggle={onToggle}
        description="The operator image is public on GitHub Container Registry. EKS nodes with internet access can pull it directly.">
        <CodeBlock code="docker pull ghcr.io/runelock-io/rune-operator:latest" />
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border space-y-1">
          <p><strong>Private subnets?</strong> Mirror the image to ECR first:</p>
        </div>
        <CodeBlock code={`ECR_REPO=$AWS_ACCOUNT.dkr.ecr.$AWS_REGION.amazonaws.com/rune-operator

aws ecr create-repository --repository-name rune-operator --region $AWS_REGION
aws ecr get-login-password | docker login --username AWS \\
  --password-stdin $AWS_ACCOUNT.dkr.ecr.$AWS_REGION.amazonaws.com

docker pull ghcr.io/runelock-io/rune-operator:latest
docker tag ghcr.io/runelock-io/rune-operator:latest $ECR_REPO:latest
docker push $ECR_REPO:latest`} />
      </Step>

      <Step id="eks-connectivity" number={3} title="Ensure EKS nodes can reach Rune" done={!!steps['eks-connectivity']} onToggle={onToggle}
        description="Your Rune server must be reachable from EKS worker nodes. The recommended setup is Rune on EC2 in the same VPC, accessed via private IP.">
        <CodeBlock code={`# Test connectivity from inside the cluster:
kubectl run curl-test --image=curlimages/curl --rm -it --restart=Never -- \\
  curl -s http://<rune-ec2-private-ip>:2710/status`} />
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border">
          If your Rune server is public-facing, make sure port 2710 is open in its security group for inbound traffic from the EKS node security group.
        </div>
      </Step>

      <Step id="eks-token" number={4} title="Create an operator token in Rune" done={!!steps['eks-token']} onToggle={onToggle}
        description="In the Tokens view, create a token scoped to the namespaces the operator should sync. Copy the rnk_… value.">
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-muted/50 border border-border">
          Scope the token to only the namespaces it needs. Minimum permission: <InlineCode>read</InlineCode>.
        </div>
      </Step>

      <Step id="eks-deploy" number={5} title="Deploy the operator" done={!!steps['eks-deploy']} onToggle={onToggle}
        description="Create the rune-system namespace, store credentials as a Secret, and apply the manifest.">
        <CodeBlock code={`kubectl create namespace rune-system

kubectl create secret generic rune-operator-credentials \\
  -n rune-system \\
  --from-literal=RUNE_SERVER="http://<rune-ec2-private-ip>:2710" \\
  --from-literal=RUNE_TOKEN="rnk_<your-token>"

kubectl apply -f https://github.com/runelock-io/rune/raw/main/config/operator/deploy.yaml`} />
      </Step>

      <Step id="eks-verify" number={6} title="Verify the rollout" done={!!steps['eks-verify']} onToggle={onToggle}
        description="Check the deployment status and inspect logs.">
        <CodeBlock code={`kubectl rollout status deployment/rune-operator -n rune-system
kubectl logs -n rune-system -l app=rune-operator --tail=50`} />
      </Step>

      <Step id="eks-mapping" number={7} title="Create a mapping and verify sync" done={!!steps['eks-mapping']} onToggle={onToggle}
        description="Create a mapping in the UI above. The operator will sync it within its poll interval.">
        <CodeBlock code={`kubectl get secret <target-secret> -n <target-ns>
kubectl describe secret <target-secret> -n <target-ns>`} />
        <div className="text-xs text-muted-foreground p-3 rounded-md bg-amber-500/10 border border-amber-500/20">
          <strong>Key name note:</strong> <InlineCode>/</InlineCode> in Rune key names is replaced with <InlineCode>_</InlineCode> in Kubernetes. <InlineCode>db/password</InlineCode> → <InlineCode>db_password</InlineCode>.
        </div>
      </Step>
    </div>
  )
}

type TabId = 'quickstart' | 'kind' | 'eks'

const TAB_STEP_COUNTS: Record<TabId, number> = {
  quickstart: 4,
  kind: 7,
  eks: 7,
}

const TAB_STEP_IDS: Record<TabId, string[]> = {
  quickstart: ['qs-token', 'qs-deploy', 'qs-verify', 'qs-mapping'],
  kind: ['kind-prereqs', 'kind-cluster', 'kind-token', 'kind-url', 'kind-deploy', 'kind-verify', 'kind-mapping'],
  eks: ['eks-prereqs', 'eks-image', 'eks-connectivity', 'eks-token', 'eks-deploy', 'eks-verify', 'eks-mapping'],
}

export function K8sInstallGuide() {
  const [expanded, setExpanded] = useState(false)
  const [activeTab, setActiveTab] = useState<TabId>('quickstart')
  const [steps, setSteps] = useState<StepDone>({})

  useEffect(() => {
    try {
      const saved = localStorage.getItem(STORAGE_KEY)
      if (saved) setSteps(JSON.parse(saved))
    } catch {}
  }, [])

  function toggleStep(id: string) {
    setSteps(prev => {
      const next = { ...prev, [id]: !prev[id] }
      try { localStorage.setItem(STORAGE_KEY, JSON.stringify(next)) } catch {}
      return next
    })
  }

  function resetTab(tab: TabId) {
    setSteps(prev => {
      const next = { ...prev }
      TAB_STEP_IDS[tab].forEach(id => delete next[id])
      try { localStorage.setItem(STORAGE_KEY, JSON.stringify(next)) } catch {}
      return next
    })
  }

  const doneCount = TAB_STEP_IDS[activeTab].filter(id => steps[id]).length
  const totalCount = TAB_STEP_COUNTS[activeTab]
  const allDone = doneCount === totalCount

  return (
    <div className={cn(
      'rounded-xl border transition-all duration-200',
      allDone
        ? 'border-emerald-500/30 bg-emerald-500/5'
        : 'border-border bg-card',
    )}>
      {/* Header / toggle */}
      <button
        className="w-full flex items-center gap-3 px-5 py-4 text-left"
        onClick={() => setExpanded(v => !v)}
      >
        <div className={cn(
          'h-7 w-7 rounded-lg flex items-center justify-center shrink-0',
          allDone ? 'bg-emerald-500/20' : 'bg-muted',
        )}>
          <BookOpen className={cn('h-3.5 w-3.5', allDone ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground')} />
        </div>

        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2">
            <span className="text-sm font-semibold">Operator Setup Guide</span>
            {allDone && (
              <span className="text-[10px] font-medium text-emerald-600 dark:text-emerald-400 bg-emerald-500/15 px-2 py-0.5 rounded-full">
                Complete
              </span>
            )}
          </div>
          <div className="flex items-center gap-3 mt-0.5">
            <p className="text-xs text-muted-foreground">
              Deploy the rune-operator to sync secrets into Kubernetes
            </p>
            {expanded && (
              <div className="flex items-center gap-1.5 shrink-0">
                <div className="h-1 w-20 rounded-full bg-muted overflow-hidden">
                  <div
                    className="h-full rounded-full bg-emerald-500 transition-all duration-300"
                    style={{ width: `${(doneCount / totalCount) * 100}%` }}
                  />
                </div>
                <span className="text-[10px] text-muted-foreground tabular-nums">{doneCount}/{totalCount}</span>
              </div>
            )}
          </div>
        </div>

        {expanded
          ? <ChevronDown className="h-4 w-4 text-muted-foreground shrink-0" />
          : <ChevronRight className="h-4 w-4 text-muted-foreground shrink-0" />}
      </button>

      {/* Body */}
      {expanded && (
        <div className="px-5 pb-5 border-t border-border">
          <Tabs value={activeTab} onValueChange={v => setActiveTab(v as TabId)}>
            <div className="flex items-center justify-between pt-4 pb-1">
              <TabsList className="h-8 text-xs">
                <TabsTrigger value="quickstart" className="text-xs px-3">Quick Start</TabsTrigger>
                <TabsTrigger value="kind" className="text-xs px-3">Local (Kind)</TabsTrigger>
                <TabsTrigger value="eks" className="text-xs px-3">Production (EKS)</TabsTrigger>
              </TabsList>
              <div className="flex items-center gap-3">
                {doneCount > 0 && (
                  <button
                    onClick={() => resetTab(activeTab)}
                    className="text-[11px] text-muted-foreground hover:text-foreground underline-offset-2 hover:underline transition-colors"
                  >
                    Reset progress
                  </button>
                )}
                <a
                  href="https://github.com/runelock-io/rune"
                  target="_blank"
                  rel="noopener noreferrer"
                  onClick={e => e.stopPropagation()}
                  className="flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground transition-colors"
                >
                  <ExternalLink className="h-3 w-3" />
                  Full docs
                </a>
              </div>
            </div>

            <TabsContent value="quickstart">
              <QuickStartTab steps={steps} onToggle={toggleStep} />
            </TabsContent>
            <TabsContent value="kind">
              <KindTab steps={steps} onToggle={toggleStep} />
            </TabsContent>
            <TabsContent value="eks">
              <EKSTab steps={steps} onToggle={toggleStep} />
            </TabsContent>
          </Tabs>
        </div>
      )}
    </div>
  )
}
