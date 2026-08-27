import {describe,expect,it,vi} from 'vitest';import {api,ApiError} from './client';
describe('api client',()=>{it('maps structured errors',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue({ok:false,status:422,json:async()=>({code:'rejected',message:'no'})}));await expect(api('/x')).rejects.toEqual(expect.objectContaining({status:422,code:'rejected'}));vi.unstubAllGlobals()})})
