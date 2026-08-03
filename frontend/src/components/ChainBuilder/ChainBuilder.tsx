import { useState, useCallback, useRef, useMemo, useEffect, type DragEvent } from 'react';
import {
  ReactFlow,
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  MarkerType,
  ReactFlowProvider,
  useReactFlow,
} from '@xyflow/react';
import type { Node, Edge, Connection, NodeTypes } from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import AgentNode from './AgentNode';
import type { AgentNodeData } from './AgentNode';
import type { Agent } from '../../types/agent';
import './ChainBuilder.css';

interface ChainBuilderProps {
  agents: Agent[];
  initialAgentIds: string[];
  onChainChange: (agentIds: string[]) => void;
}

const NODE_TYPES: NodeTypes = { agentNode: AgentNode };
const HORIZONTAL_SPACING = 320;
const VERTICAL_CENTER = 200;

function nodeIdToIndex(nodeId: string): number {
  return parseInt(nodeId.replace('agent-', ''), 10);
}

function buildNodesAndEdges(
  agentIds: string[],
  agentMap: Map<string, Agent>,
  onRemove: (id: string) => void,
): { nodes: Node[]; edges: Edge[] } {
  const nodes: Node[] = agentIds.map((agentId, i) => {
    const agent = agentMap.get(agentId);
    return {
      id: `agent-${i}`,
      type: 'agentNode',
      position: { x: 80 + i * HORIZONTAL_SPACING, y: VERTICAL_CENTER },
      data: {
        label: agent?.name ?? agentId,
        model: agent?.llm_model_name ?? '',
        description: agent?.description ?? '',
        sequenceIndex: i,
        totalNodes: agentIds.length,
        onRemove,
      } as AgentNodeData,
      draggable: true,
    };
  });

  const edges: Edge[] = [];
  for (let i = 0; i < agentIds.length - 1; i++) {
    edges.push({
      id: `e-${i}-${i + 1}`,
      source: `agent-${i}`,
      target: `agent-${i + 1}`,
      type: 'smoothstep',
      animated: true,
      style: { stroke: 'var(--primary)', strokeWidth: 2 },
      markerEnd: { type: MarkerType.ArrowClosed, color: 'var(--primary)' },
    });
  }

  return { nodes, edges };
}

function ChainBuilderInner({ agents, initialAgentIds, onChainChange }: ChainBuilderProps) {
  const reactFlowWrapper = useRef<HTMLDivElement>(null);
  const { screenToFlowPosition } = useReactFlow();

  const agentMap = useMemo(() => new Map(agents.map((a) => [a.id, a])), [agents]);
  const [chainAgentIds, setChainAgentIds] = useState<string[]>(initialAgentIds);
  const [searchTerm, setSearchTerm] = useState('');

  const removeNode = useCallback((nodeId: string) => {
    const idx = nodeIdToIndex(nodeId);
    setChainAgentIds((prev) => prev.filter((_, i) => i !== idx));
  }, []);

  const { nodes: builtNodes, edges: builtEdges } = useMemo(
    () => buildNodesAndEdges(chainAgentIds, agentMap, removeNode),
    [chainAgentIds, agentMap, removeNode],
  );

  const [nodes, setNodes, onNodesChange] = useNodesState(builtNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(builtEdges);

  useEffect(() => {
    setNodes(builtNodes);
    setEdges(builtEdges);
  }, [builtNodes, builtEdges, setNodes, setEdges]);

  useEffect(() => {
    onChainChange(chainAgentIds);
  }, [chainAgentIds, onChainChange]);

  // When user draws a connection from source → target, reorder:
  // move the source agent to be immediately before the target agent.
  const onConnect = useCallback(
    (params: Connection) => {
      if (!params.source || !params.target || params.source === params.target) return;
      const srcIdx = nodeIdToIndex(params.source);
      const tgtIdx = nodeIdToIndex(params.target);

      setChainAgentIds((prev) => {
        const arr = [...prev];
        const movedAgent = arr.splice(srcIdx, 1)[0];
        const newTgtIdx = tgtIdx > srcIdx ? tgtIdx - 1 : tgtIdx;
        arr.splice(newTgtIdx, 0, movedAgent);
        return arr;
      });
    },
    [],
  );

  // Reorder by drag position on canvas
  const onNodeDragStop = useCallback(
    (_event: React.MouseEvent, _node: Node) => {
      setNodes((currentNodes) => {
        const indexed = currentNodes
          .filter((n) => n.id.startsWith('agent-'))
          .map((n) => ({ x: n.position.x, originalIdx: nodeIdToIndex(n.id) }))
          .sort((a, b) => a.x - b.x);

        const reorderedIds = indexed.map((item) => chainAgentIds[item.originalIdx]);
        const changed = reorderedIds.some((id, i) => id !== chainAgentIds[i]);
        if (changed) {
          setChainAgentIds(reorderedIds);
        }
        return currentNodes;
      });
    },
    [chainAgentIds, setNodes],
  );

  const onDragOver = useCallback((event: DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
  }, []);

  const onDrop = useCallback(
    (event: DragEvent) => {
      event.preventDefault();
      const agentId = event.dataTransfer.getData('application/agent-id');
      if (!agentId) return;

      const dropPosition = screenToFlowPosition({ x: event.clientX, y: event.clientY });

      setChainAgentIds((prev) => {
        if (prev.length === 0) return [agentId];
        let insertIdx = prev.length;
        for (let i = 0; i < prev.length; i++) {
          const slotX = 80 + i * HORIZONTAL_SPACING;
          if (dropPosition.x < slotX + HORIZONTAL_SPACING / 2) {
            insertIdx = i;
            break;
          }
        }
        const arr = [...prev];
        arr.splice(insertIdx, 0, agentId);
        return arr;
      });
    },
    [screenToFlowPosition],
  );

  const onDragStartSidebar = (event: DragEvent, agentId: string) => {
    event.dataTransfer.setData('application/agent-id', agentId);
    event.dataTransfer.effectAllowed = 'move';
  };

  const filteredAgents = useMemo(() => {
    if (!searchTerm) return agents;
    const lower = searchTerm.toLowerCase();
    return agents.filter(
      (a) => a.name.toLowerCase().includes(lower) || (a.description ?? '').toLowerCase().includes(lower),
    );
  }, [agents, searchTerm]);

  const agentsInChain = new Set(chainAgentIds);

  return (
    <div className="chain-builder">
      {/* ── Agent Panel (sidebar) ────────────────────── */}
      <aside className="chain-sidebar">
        <div className="chain-sidebar-header">
          <span className="material-icons-outlined">smart_toy</span>
          <h3>Agents</h3>
        </div>
        <div className="chain-sidebar-search">
          <span className="material-icons-outlined search-icon">search</span>
          <input
            type="text"
            placeholder="Search agents..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>
        <div className="chain-sidebar-list">
          {filteredAgents.map((agent) => {
            const inChain = agentsInChain.has(agent.id);
            return (
              <div
                key={agent.id}
                className={`sidebar-agent-card ${inChain ? 'in-chain' : ''}`}
                draggable={!inChain}
                onDragStart={(e) => onDragStartSidebar(e, agent.id)}
              >
                <div className="sidebar-agent-top">
                  <span className="sidebar-agent-name">{agent.name}</span>
                  {inChain && (
                    <span className="sidebar-in-chain-badge">
                      <span className="material-icons-outlined">check_circle</span>
                    </span>
                  )}
                </div>
                {agent.llm_model_name && (
                  <span className="sidebar-agent-model">
                    <span className="material-icons-outlined">memory</span>
                    {agent.llm_model_name}
                  </span>
                )}
                {agent.description && (
                  <span className="sidebar-agent-desc">
                    {agent.description.length > 50 ? agent.description.slice(0, 50) + '...' : agent.description}
                  </span>
                )}
                {!inChain && (
                  <button
                    type="button"
                    className="sidebar-add-btn"
                    onClick={() => setChainAgentIds((prev) => [...prev, agent.id])}
                    title="Add to chain"
                  >
                    <span className="material-icons-outlined">add_circle</span>
                  </button>
                )}
              </div>
            );
          })}
          {filteredAgents.length === 0 && (
            <div className="sidebar-empty">
              {searchTerm ? 'No agents match your search.' : 'No agents available.'}
            </div>
          )}
        </div>
        <div className="chain-sidebar-hint">
          <span className="material-icons-outlined">info</span>
          Draw an arrow from any node to another to reorder the chain
        </div>
      </aside>

      {/* ── Flow Canvas ──────────────────────────────── */}
      <div className="chain-canvas" ref={reactFlowWrapper}>
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onNodeDragStop={onNodeDragStop}
          onDrop={onDrop}
          onDragOver={onDragOver}
          nodeTypes={NODE_TYPES}
          fitView
          fitViewOptions={{ padding: 0.3 }}
          proOptions={{ hideAttribution: true }}
          defaultEdgeOptions={{
            animated: true,
            style: { stroke: 'var(--primary)', strokeWidth: 2 },
          }}
        >
          <Background gap={20} size={1} />
          <Controls showInteractive={false} />
          <MiniMap
            nodeStrokeWidth={3}
            pannable
            zoomable
            style={{ background: 'var(--bg-secondary)', borderRadius: 8 }}
          />
        </ReactFlow>

        {chainAgentIds.length === 0 && (
          <div className="canvas-empty-overlay">
            <span className="material-icons-outlined">drag_indicator</span>
            <p>Drag agents from the sidebar to build your chain</p>
          </div>
        )}
      </div>
    </div>
  );
}

export default function ChainBuilder(props: ChainBuilderProps) {
  return (
    <ReactFlowProvider>
      <ChainBuilderInner {...props} />
    </ReactFlowProvider>
  );
}
