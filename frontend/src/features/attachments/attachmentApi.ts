import { apiSlice } from '@/store/apiSlice'

export interface Attachment {
  id: string
  todo_id: string
  filename: string
  original_filename: string
  file_size: number
  mime_type: string
  storage_path: string
  created_at: string
}

export const attachmentApi = apiSlice.injectEndpoints({
  endpoints: (builder) => ({
    getAttachments: builder.query<Attachment[], string>({
      query: (todoId) => `/todos/${todoId}/attachments`,
      providesTags: ['Attachments'],
    }),
    uploadAttachment: builder.mutation<Attachment, { todoId: string; file: File }>({
      query: ({ todoId, file }) => {
        const formData = new FormData()
        formData.append('file', file)
        return {
          url: `/todos/${todoId}/attachments`,
          method: 'POST',
          body: formData,
        }
      },
      invalidatesTags: ['Attachments'],
    }),
    downloadAttachment: builder.query<Blob, string>({
      query: (id) => ({
        url: `/attachments/${id}`,
        responseHandler: (response) => response.blob(),
      }),
    }),
    deleteAttachment: builder.mutation<void, string>({
      query: (id) => ({
        url: `/attachments/${id}`,
        method: 'DELETE',
      }),
      invalidatesTags: ['Attachments'],
    }),
  }),
})

export const {
  useGetAttachmentsQuery,
  useUploadAttachmentMutation,
  useLazyDownloadAttachmentQuery,
  useDeleteAttachmentMutation,
} = attachmentApi
