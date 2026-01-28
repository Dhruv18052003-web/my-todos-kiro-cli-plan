import { useRef, useState } from 'react'
import { useGetAttachmentsQuery } from '@/features/attachments/attachmentApi'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

interface AttachmentsViewProps {
  todoId: string
  onUpload: (todoId: string, file: File) => void
  onDownload: (id: string, filename: string) => void
  onDelete: (id: string) => void
}

export default function AttachmentsView({ todoId, onUpload, onDownload, onDelete }: AttachmentsViewProps) {
  const { data: attachments = [], isLoading } = useGetAttachmentsQuery(todoId)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [isDragging, setIsDragging] = useState(false)

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) {
      onUpload(todoId, file)
      if (fileInputRef.current) fileInputRef.current.value = ''
    }
  }

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault()
    setIsDragging(true)
  }

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault()
    setIsDragging(false)
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setIsDragging(false)
    const file = e.dataTransfer.files?.[0]
    if (file) {
      onUpload(todoId, file)
    }
  }

  const formatFileSize = (bytes: number) => {
    if (bytes < 1024) return bytes + ' B'
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  }

  return (
    <div className="space-y-4">
      {/* Upload */}
      <div 
        className={`border-2 border-dashed rounded-lg p-6 text-center transition-colors ${
          isDragging 
            ? 'border-purple-500 bg-purple-500/10' 
            : 'border-white/20'
        }`}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        <Input
          ref={fileInputRef}
          type="file"
          onChange={handleFileSelect}
          className="hidden"
          id={`file-${todoId}`}
        />
        <label htmlFor={`file-${todoId}`} className="cursor-pointer">
          <div className="text-4xl mb-2">📎</div>
          <p className="text-white mb-1">Click to upload or drag & drop</p>
          <p className="text-sm text-gray-400">Max 10MB</p>
        </label>
      </div>

      {/* Attachments List */}
      {isLoading ? (
        <p className="text-gray-400 text-center">Loading...</p>
      ) : attachments.length === 0 ? (
        <p className="text-gray-400 text-center">No attachments</p>
      ) : (
        <div className="space-y-2">
          {attachments.map((att) => (
            <div key={att.id} className="flex items-center justify-between p-3 bg-white/10 rounded-lg">
              <div className="flex-1">
                <p className="text-white font-medium">{att.original_filename}</p>
                <p className="text-sm text-gray-400">{formatFileSize(att.file_size)}</p>
              </div>
              <div className="flex gap-2">
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => onDownload(att.id, att.original_filename)}
                  className="bg-white/10 border-white/20 text-white hover:bg-white/20"
                >
                  Download
                </Button>
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => onDelete(att.id)}
                  className="bg-red-500/20 border-red-500/50 text-red-300 hover:bg-red-500/30"
                >
                  Delete
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
