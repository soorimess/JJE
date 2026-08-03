import { memo } from 'react';
import { Handle, Position } from '@xyflow/react';
import type { NodeProps } from '@xyflow/react';

export interface AgentNodeData {
  label: string;
  model: string;
  description: string;
  sequenceIndex: number;
  totalNodes: number;
  onRemove: (nodeId: string) => void;
  [key: string]: unknown;
}

function AgentNode({ id, data }: NodeProps) {
  const d = data as AgentNodeData;
  const isFirst = d.sequenceIndex === 0;
  const isLast = d.sequenceIndex === d.totalNodes - 1;

  return (
    <div className="agent-node">
      <Handle type="target" position={Position.Left} className="agent-handle agent-handle-target" />

      <div className="agent-node-header">
        <span className="agent-node-badge">{d.sequenceIndex + 1}</span>
        <span className="agent-node-title">{d.label}</span>
        <button
          type="button"
          className="agent-node-remove"
          onClick={(e) => { e.stopPropagation(); d.onRemove(id); }}
          title="Remove from chain"
        >
          <span className="material-icons-outlined">close</span>
        </button>
      </div>

      {d.model && (
        <div className="agent-node-detail">
          <span className="material-icons-outlined">memory</span>
          {d.model}
        </div>
      )}

      {d.description && (
        <div className="agent-node-desc">{d.description.length > 60 ? d.description.slice(0, 60) + '...' : d.description}</div>
      )}

      <div className="agent-node-footer">
        {isFirst && <span className="agent-node-tag tag-start">Start</span>}
        {isLast && d.totalNodes > 1 && <span className="agent-node-tag tag-end">End</span>}
        {!isFirst && !isLast && <span />}
      </div>

      <Handle type="source" position={Position.Right} className="agent-handle agent-handle-source" />
    </div>
  );
}

export default memo(AgentNode);
