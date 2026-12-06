import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Button } from '@/components/ui/button'

type RecordRow = {id:string;name:string;slug:string;member_count:number;student_count:number;created_at:string;actor_email:string;organization_name:string;action:string;target_id:string}
export function PlatformRecords({kind}:{kind:'organizations'|'audit-logs'}){
 const [page,setPage]=useState(1)
 const list=useQuery({queryKey:['platform',kind,page],queryFn:()=>api<RecordRow[]>(`/admin/${kind}?page=${page}`)})
 const organizations=kind==='organizations'
 const headers=organizations?['Organization','Slug','Members','Students','Created']:['Time','Actor','Organization','Action','Target']
 return <Card><CardHeader><CardTitle>{organizations?'All organizations':'Audit Log'}</CardTitle><CardDescription>{organizations?'Training organizations across the platform.':'Recorded student changes and platform user administration.'}</CardDescription></CardHeader><CardContent>
 {list.isPending?<p>Loading…</p>:list.error?<p role="alert" className="text-destructive">{list.error.message}</p>:!list.data?.length?<p className="py-12 text-center text-muted-foreground">{organizations?'No organizations yet.':'No audit events recorded.'}</p>:<div className="overflow-x-auto"><table className="w-full text-left text-sm"><thead><tr className="border-b">{headers.map(h=><th key={h} className="p-3 font-medium text-muted-foreground">{h}</th>)}</tr></thead><tbody>{list.data.slice(0,50).map(row=><tr key={row.id} className="border-b last:border-0">{(organizations?[row.name,row.slug,row.member_count,row.student_count,new Date(row.created_at).toLocaleString()]:[new Date(row.created_at).toLocaleString(),row.actor_email,row.organization_name,row.action,row.target_id]).map((value,i)=><td key={i} className="p-3">{value}</td>)}</tr>)}</tbody></table></div>}
 <div className="mt-5 flex items-center justify-end gap-3"><Button variant="outline" disabled={page===1||list.isFetching} onClick={()=>setPage(page-1)}>Previous</Button><span className="text-sm">Page {page}</span><Button variant="outline" disabled={!list.data||list.data.length<=50||list.isFetching} onClick={()=>setPage(page+1)}>Next</Button></div>
 </CardContent></Card>
}
