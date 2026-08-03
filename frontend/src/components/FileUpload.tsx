import { useRef, useState } from 'react';
import './FileUpload.css';

interface FileUploadProps {
  onFileSelected: (base64: string) => void;
}

export default function FileUpload({ onFileSelected }: FileUploadProps) {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [fileName, setFileName] = useState('');

  function handleFile(file: File) {
    if (!file.name.endsWith('.json')) return;
    setFileName(file.name);
    const reader = new FileReader();
    reader.onload = () => {
      const bytes = new Uint8Array(reader.result as ArrayBuffer);
      let binary = '';
      for (let i = 0; i < bytes.length; i++) {
        binary += String.fromCharCode(bytes[i]);
      }
      onFileSelected(btoa(binary));
    };
    reader.readAsArrayBuffer(file);
  }

  function onFileInputChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (file) handleFile(file);
    e.target.value = '';
  }

  function onDrop(e: React.DragEvent) {
    e.preventDefault();
    e.stopPropagation();
    const file = e.dataTransfer?.files?.[0];
    if (file && file.name.endsWith('.json')) handleFile(file);
  }

  function onDragOver(e: React.DragEvent) {
    e.preventDefault();
    e.stopPropagation();
  }

  return (
    <div
      className="dropzone"
      onClick={() => fileInputRef.current?.click()}
      onDrop={onDrop}
      onDragOver={onDragOver}
    >
      <input
        ref={fileInputRef}
        type="file"
        accept=".json"
        hidden
        onChange={onFileInputChange}
      />
      <span className="material-icons-outlined dropzone-icon">upload_file</span>
      <span className="dropzone-text">
        {fileName || 'Drop scenario file here or click to browse'}
      </span>
    </div>
  );
}
