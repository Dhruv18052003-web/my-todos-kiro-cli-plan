import { useState, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { useDispatch } from 'react-redux'
import { logout } from '@/features/auth/authSlice'
import { useGetTodosQuery, useCreateTodoMutation, useUpdateTodoMutation, useDeleteTodoMutation, type Todo } from '@/features/todos/todoApi'
import { useGetCategoriesQuery, useCreateCategoryMutation, useDeleteCategoryMutation } from '@/features/categories/categoryApi'
import { useUploadAttachmentMutation, useLazyDownloadAttachmentQuery, useDeleteAttachmentMutation } from '@/features/attachments/attachmentApi'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import AttachmentsView from '@/components/AttachmentsView'

export default function TodosPage() {
  const categoryNameRef = useRef<HTMLInputElement>(null)
  const [statusFilter, setStatusFilter] = useState('')
  const [priorityFilter, setPriorityFilter] = useState('')
  const [categoryFilter, setCategoryFilter] = useState('')
  const [search, setSearch] = useState('')
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [isCategoryOpen, setIsCategoryOpen] = useState(false)
  const [editingTodo, setEditingTodo] = useState<Todo | null>(null)
  const [deletingId, setDeletingId] = useState<string | null>(null)
  const [viewingAttachments, setViewingAttachments] = useState<string | null>(null)

  const { data: todos = [], isLoading } = useGetTodosQuery({ 
    status: statusFilter.trim() || undefined, 
    priority: priorityFilter.trim() || undefined, 
    search 
  })
  const { data: categories = [] } = useGetCategoriesQuery()
  const [createTodo] = useCreateTodoMutation()
  const [updateTodo] = useUpdateTodoMutation()
  const [deleteTodo] = useDeleteTodoMutation()
  const [createCategory] = useCreateCategoryMutation()
  const [deleteCategory] = useDeleteCategoryMutation()
  const [uploadAttachment] = useUploadAttachmentMutation()
  const [downloadAttachment] = useLazyDownloadAttachmentQuery()
  const [deleteAttachment] = useDeleteAttachmentMutation()

  const dispatch = useDispatch()
  const navigate = useNavigate()

  const handleLogout = () => {
    dispatch(logout())
    navigate('/login')
  }

  const handleCreate = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const formData = new FormData(e.currentTarget)
    const categoryId = formData.get('category_id') as string
    await createTodo({
      title: formData.get('title') as string,
      description: formData.get('description') as string,
      priority: formData.get('priority') as 'low' | 'medium' | 'high',
      category_id: categoryId || undefined,
    })
    setIsCreateOpen(false)
    e.currentTarget.reset()
  }

  const handleUpdate = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!editingTodo) return
    const formData = new FormData(e.currentTarget)
    const categoryId = formData.get('category_id') as string
    await updateTodo({
      id: editingTodo.id,
      data: {
        title: formData.get('title') as string,
        description: formData.get('description') as string,
        status: formData.get('status') as 'pending' | 'in_progress' | 'completed',
        priority: formData.get('priority') as 'low' | 'medium' | 'high',
        category_id: categoryId || undefined,
      },
    })
    setEditingTodo(null)
  }

  const handleCreateCategory = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const formData = new FormData(e.currentTarget)
    try {
      await createCategory({
        name: formData.get('name') as string,
        color: formData.get('color') as string,
      }).unwrap()
      // Clear the input field directly
      if (categoryNameRef.current) {
        categoryNameRef.current.value = ''
      }
    } catch (error) {
      console.error('Failed to create category:', error)
    }
  }

  const filteredTodos = categoryFilter
    ? todos.filter(todo => todo.category_id === categoryFilter)
    : todos

  const handleFileUpload = async (todoId: string, file: File) => {
    await uploadAttachment({ todoId, file })
  }

  const handleDownload = async (id: string, filename: string) => {
    const result = await downloadAttachment(id)
    if (result.data) {
      const url = window.URL.createObjectURL(result.data)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      a.click()
      window.URL.revokeObjectURL(url)
    }
  }

  const handleDelete = async (id: string) => {
    await deleteTodo(id)
    setDeletingId(null)
  }

  const getPriorityColor = (priority: string) => {
    switch (priority) {
      case 'high': return 'bg-red-500'
      case 'medium': return 'bg-yellow-500'
      case 'low': return 'bg-green-500'
      default: return 'bg-gray-500'
    }
  }

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'completed': return 'bg-green-500'
      case 'in_progress': return 'bg-blue-500'
      case 'pending': return 'bg-gray-500'
      default: return 'bg-gray-500'
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-900 via-purple-900 to-slate-900">
      {/* Header */}
      <div className="bg-white/10 backdrop-blur-xl border-b border-white/20">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <h1 className="text-2xl font-bold text-white">My Todos</h1>
          <div className="flex gap-2">
            <Dialog open={isCategoryOpen} onOpenChange={setIsCategoryOpen}>
              <DialogTrigger asChild>
                <Button variant="outline" className="bg-white/10 border-white/20 text-white hover:bg-white/20">
                  📁 Categories
                </Button>
              </DialogTrigger>
              <DialogContent className="bg-slate-900 border-white/20 text-white max-w-2xl">
                <DialogHeader>
                  <DialogTitle>Manage Categories</DialogTitle>
                </DialogHeader>
                <div className="space-y-4">
                  <form onSubmit={handleCreateCategory} className="flex gap-2">
                    <Input ref={categoryNameRef} name="name" placeholder="Category name" required className="bg-white/10 border-white/20 text-white" />
                    <Input name="color" type="color" defaultValue="#8b5cf6" className="w-20 bg-white/10 border-white/20" />
                    <Button type="submit" className="bg-gradient-to-r from-purple-500 to-pink-500">Add</Button>
                  </form>
                  <div className="space-y-2 max-h-60 overflow-y-auto">
                    {categories.map((cat) => (
                      <div key={cat.id} className="flex items-center justify-between p-3 bg-white/10 rounded-lg">
                        <div className="flex items-center gap-3">
                          <div className="w-6 h-6 rounded" style={{ backgroundColor: cat.color || '#8b5cf6' }}></div>
                          <span>{cat.name}</span>
                        </div>
                        <Button size="sm" variant="outline" onClick={() => deleteCategory(cat.id)} className="bg-red-500/20 border-red-500/50 text-red-300">
                          Delete
                        </Button>
                      </div>
                    ))}
                  </div>
                </div>
              </DialogContent>
            </Dialog>
            <Button onClick={handleLogout} variant="outline" className="bg-white/10 border-white/20 text-white hover:bg-white/20">
              Logout
            </Button>
          </div>
        </div>
      </div>

      <div className="container mx-auto px-4 py-8">
        {/* Filters and Create */}
        <div className="bg-white/10 backdrop-blur-xl rounded-2xl border border-white/20 p-6 mb-6">
          <div className="flex flex-wrap gap-4 items-end">
            <div className="flex-1 min-w-[200px]">
              <Label className="text-white text-sm mb-2 block">Search</Label>
              <Input
                placeholder="Search todos..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="bg-white/10 border-white/20 text-white placeholder:text-gray-400"
              />
            </div>
            <div className="w-40">
              <Label className="text-white text-sm mb-2 block">Status</Label>
              <Select value={statusFilter} onValueChange={setStatusFilter}>
                <SelectTrigger className="bg-white/10 border-white/20 text-white">
                  <SelectValue placeholder="All" />
                </SelectTrigger>
                <SelectContent position="popper" className="bg-slate-900 border-white/20 text-white">
                  <SelectItem value=" ">All</SelectItem>
                  <SelectItem value="pending">Pending</SelectItem>
                  <SelectItem value="in_progress">In Progress</SelectItem>
                  <SelectItem value="completed">Completed</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="w-40">
              <Label className="text-white text-sm mb-2 block">Priority</Label>
              <Select value={priorityFilter} onValueChange={setPriorityFilter}>
                <SelectTrigger className="bg-white/10 border-white/20 text-white">
                  <SelectValue placeholder="All" />
                </SelectTrigger>
                <SelectContent position="popper" className="bg-slate-900 border-white/20 text-white">
                  <SelectItem value=" ">All</SelectItem>
                  <SelectItem value="low">Low</SelectItem>
                  <SelectItem value="medium">Medium</SelectItem>
                  <SelectItem value="high">High</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="w-40">
              <Label className="text-white text-sm mb-2 block">Category</Label>
              <Select value={categoryFilter} onValueChange={setCategoryFilter}>
                <SelectTrigger className="bg-white/10 border-white/20 text-white">
                  <SelectValue placeholder="All" />
                </SelectTrigger>
                <SelectContent position="popper" className="bg-slate-900 border-white/20 text-white">
                  <SelectItem value=" ">All</SelectItem>
                  {categories.map((cat) => (
                    <SelectItem key={cat.id} value={cat.id}>{cat.name}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
              <DialogTrigger asChild>
                <Button className="bg-gradient-to-r from-purple-500 to-pink-500 hover:from-purple-600 hover:to-pink-600">
                  + New Todo
                </Button>
              </DialogTrigger>
              <DialogContent className="bg-slate-900 border-white/20 text-white overflow-visible">
                <DialogHeader>
                  <DialogTitle>Create New Todo</DialogTitle>
                </DialogHeader>
                <form onSubmit={handleCreate} className="space-y-4">
                  <div>
                    <Label>Title</Label>
                    <Input name="title" required className="bg-white/10 border-white/20 text-white" />
                  </div>
                  <div>
                    <Label>Description</Label>
                    <Input name="description" className="bg-white/10 border-white/20 text-white" />
                  </div>
                  <div>
                    <Label>Category</Label>
                    <Select name="category_id">
                      <SelectTrigger className="bg-white/10 border-white/20 text-white">
                        <SelectValue placeholder="None" />
                      </SelectTrigger>
                      <SelectContent position="popper" className="z-[9999] bg-slate-900 border-white/20 text-white" style={{ zIndex: 9999 }}>
                        <SelectItem value=" ">None</SelectItem>
                        {categories.map((cat) => (
                          <SelectItem key={cat.id} value={cat.id}>{cat.name}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div>
                    <Label>Priority</Label>
                    <Select name="priority" defaultValue="medium">
                      <SelectTrigger className="bg-white/10 border-white/20 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent position="popper" className="z-[9998] bg-slate-900 border-white/20 text-white" style={{ zIndex: 9998 }}>
                        <SelectItem value="low">Low</SelectItem>
                        <SelectItem value="medium">Medium</SelectItem>
                        <SelectItem value="high">High</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <Button type="submit" className="w-full bg-gradient-to-r from-purple-500 to-pink-500">
                    Create
                  </Button>
                </form>
              </DialogContent>
            </Dialog>
          </div>
        </div>

        {/* Todos List */}
        {isLoading ? (
          <div className="text-center text-white py-12">Loading...</div>
        ) : filteredTodos.length === 0 ? (
          <div className="text-center text-gray-400 py-12">No todos found. Create your first one!</div>
        ) : (
          <div className="grid gap-4">
            {filteredTodos.map((todo) => {
              const category = categories.find(c => c.id === todo.category_id)
              return (
              <div key={todo.id} className="bg-white/10 backdrop-blur-xl rounded-xl border border-white/20 p-6 hover:bg-white/15 transition-all">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center gap-3 mb-2">
                      <h3 className="text-xl font-semibold text-white">{todo.title}</h3>
                      <Badge className={`${getPriorityColor(todo.priority)} text-white`}>
                        {todo.priority}
                      </Badge>
                      <Badge className={`${getStatusColor(todo.status)} text-white`}>
                        {todo.status.replace('_', ' ')}
                      </Badge>
                      {category && (
                        <Badge style={{ backgroundColor: category.color || '#8b5cf6' }} className="text-white">
                          {category.name}
                        </Badge>
                      )}
                    </div>
                    {todo.description && (
                      <p className="text-gray-300 mb-3">{todo.description}</p>
                    )}
                    <p className="text-sm text-gray-400">
                      Created: {new Date(todo.created_at).toLocaleDateString('en-GB')}
                    </p>
                  </div>
                  <div className="flex gap-2">
                    <Dialog open={viewingAttachments === todo.id} onOpenChange={(open) => !open && setViewingAttachments(null)}>
                      <DialogTrigger asChild>
                        <Button size="sm" variant="outline" onClick={() => setViewingAttachments(todo.id)} className="bg-white/10 border-white/20 text-white hover:bg-white/20">
                          📎 Files
                        </Button>
                      </DialogTrigger>
                      <DialogContent className="bg-slate-900 border-white/20 text-white max-w-2xl">
                        <DialogHeader>
                          <DialogTitle>Attachments</DialogTitle>
                        </DialogHeader>
                        <AttachmentsView 
                          todoId={todo.id} 
                          onUpload={handleFileUpload}
                          onDownload={handleDownload}
                          onDelete={deleteAttachment}
                        />
                      </DialogContent>
                    </Dialog>
                    <Dialog open={editingTodo?.id === todo.id} onOpenChange={(open) => !open && setEditingTodo(null)}>
                      <DialogTrigger asChild>
                        <Button size="sm" variant="outline" onClick={() => setEditingTodo(todo)} className="bg-white/10 border-white/20 text-white hover:bg-white/20">
                          Edit
                        </Button>
                      </DialogTrigger>
                      <DialogContent className="bg-slate-900 border-white/20 text-white overflow-visible">
                        <DialogHeader>
                          <DialogTitle>Edit Todo</DialogTitle>
                        </DialogHeader>
                        <form onSubmit={handleUpdate} className="space-y-4">
                          <div>
                            <Label>Title</Label>
                            <Input name="title" defaultValue={todo.title} required className="bg-white/10 border-white/20 text-white" />
                          </div>
                          <div>
                            <Label>Description</Label>
                            <Input name="description" defaultValue={todo.description} className="bg-white/10 border-white/20 text-white" />
                          </div>
                          <div>
                            <Label>Category</Label>
                            <Select name="category_id" defaultValue={todo.category_id}>
                              <SelectTrigger className="bg-white/10 border-white/20 text-white">
                                <SelectValue placeholder="None" />
                              </SelectTrigger>
                              <SelectContent position="popper" className="z-[9999] bg-slate-900 border-white/20 text-white" style={{ zIndex: 9999 }}>
                                <SelectItem value=" ">None</SelectItem>
                                {categories.map((cat) => (
                                  <SelectItem key={cat.id} value={cat.id}>{cat.name}</SelectItem>
                                ))}
                              </SelectContent>
                            </Select>
                          </div>
                          <div>
                            <Label>Status</Label>
                            <Select name="status" defaultValue={todo.status}>
                              <SelectTrigger className="bg-white/10 border-white/20 text-white">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent position="popper" className="z-[9998] bg-slate-900 border-white/20 text-white" style={{ zIndex: 9998 }}>
                                <SelectItem value="pending">Pending</SelectItem>
                                <SelectItem value="in_progress">In Progress</SelectItem>
                                <SelectItem value="completed">Completed</SelectItem>
                              </SelectContent>
                            </Select>
                          </div>
                          <div>
                            <Label>Priority</Label>
                            <Select name="priority" defaultValue={todo.priority}>
                              <SelectTrigger className="bg-white/10 border-white/20 text-white">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent position="popper" className="z-[9997] bg-slate-900 border-white/20 text-white" style={{ zIndex: 9997 }}>
                                <SelectItem value="low">Low</SelectItem>
                                <SelectItem value="medium">Medium</SelectItem>
                                <SelectItem value="high">High</SelectItem>
                              </SelectContent>
                            </Select>
                          </div>
                          <Button type="submit" className="w-full bg-gradient-to-r from-purple-500 to-pink-500">
                            Update
                          </Button>
                        </form>
                      </DialogContent>
                    </Dialog>
                    <Dialog open={deletingId === todo.id} onOpenChange={(open) => !open && setDeletingId(null)}>
                      <DialogTrigger asChild>
                        <Button size="sm" variant="outline" onClick={() => setDeletingId(todo.id)} className="bg-red-500/20 border-red-500/50 text-red-300 hover:bg-red-500/30">
                          Delete
                        </Button>
                      </DialogTrigger>
                      <DialogContent className="bg-slate-900 border-white/20 text-white">
                        <DialogHeader>
                          <DialogTitle>Delete Todo</DialogTitle>
                        </DialogHeader>
                        <p className="text-gray-300">Are you sure you want to delete "{todo.title}"?</p>
                        <div className="flex gap-3 justify-end mt-4">
                          <Button variant="outline" onClick={() => setDeletingId(null)} className="bg-white/10 border-white/20 text-white">
                            Cancel
                          </Button>
                          <Button onClick={() => handleDelete(todo.id)} className="bg-red-500 hover:bg-red-600">
                            Delete
                          </Button>
                        </div>
                      </DialogContent>
                    </Dialog>
                  </div>
                </div>
              </div>
            )})}
          </div>
        )}
      </div>
    </div>
  )
}
