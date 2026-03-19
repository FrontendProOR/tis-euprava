import { createHttpClient } from './http'
import { API_CONFIG } from '../config/env'

const http = createHttpClient(API_CONFIG.MUP)

export const downloadCertificate = async (requestId: string) => {
  const resp = await http.get(`/api/certificates`, {
    params: { requestId },
    responseType: 'blob',
  })
  const url = URL.createObjectURL(resp.data)
  const a = document.createElement('a')
  a.href = url
  a.download = `${requestId}.pdf`
  a.click()
}
