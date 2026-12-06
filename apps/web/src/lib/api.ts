export type User = {id:string;name:string;email:string;role:'admin'|'user'}
export type Organization = {id:string;name:string;slug:string;role:'owner'|'admin'|'member'}
export type Student = {id:string;student_no:string;full_name:string;email:string;phone:string;status:string;total:number}
export async function api<T>(path:string,method='GET',body?:unknown):Promise<T>{
 const response=await fetch(`/api${path}`,{method,credentials:'include',headers:{'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body)})
 if(!response.ok){const error=await response.json().catch(()=>({error:'Request failed'}));throw new Error(error.error||'Request failed')}
 return response.status===204?undefined as T:response.json()
}
