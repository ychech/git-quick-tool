export namespace main {
	
	export class BranchInfo {
	    name: string;
	    current: boolean;
	    remote: string;
	    isRemote: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.current = source["current"];
	        this.remote = source["remote"];
	        this.isRemote = source["isRemote"];
	    }
	}
	export class CommitHistory {
	    hash: string;
	    message: string;
	    author: string;
	    date: string;
	    short: string;
	
	    static createFrom(source: any = {}) {
	        return new CommitHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.message = source["message"];
	        this.author = source["author"];
	        this.date = source["date"];
	        this.short = source["short"];
	    }
	}
	export class CreateRepoRequest {
	    platform: string;
	    token: string;
	    name: string;
	    description: string;
	    private: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateRepoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.token = source["token"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.private = source["private"];
	    }
	}
	export class CreateRepoResponse {
	    success: boolean;
	    url: string;
	    ssh_url: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateRepoResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.url = source["url"];
	        this.ssh_url = source["ssh_url"];
	        this.message = source["message"];
	    }
	}
	export class DeleteRemoteRepoRequest {
	    platform: string;
	    token: string;
	    owner: string;
	    repo: string;
	
	    static createFrom(source: any = {}) {
	        return new DeleteRemoteRepoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.token = source["token"];
	        this.owner = source["owner"];
	        this.repo = source["repo"];
	    }
	}
	export class GitCredential {
	    protocol: string;
	    host: string;
	    username: string;
	    password: string;
	    found: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GitCredential(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.protocol = source["protocol"];
	        this.host = source["host"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.found = source["found"];
	    }
	}
	export class GitResult {
	    command: string;
	    output: string;
	    error: string;
	    success: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GitResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.command = source["command"];
	        this.output = source["output"];
	        this.error = source["error"];
	        this.success = source["success"];
	    }
	}
	export class OwnerRepo {
	    owner: string;
	    repo: string;
	
	    static createFrom(source: any = {}) {
	        return new OwnerRepo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.owner = source["owner"];
	        this.repo = source["repo"];
	    }
	}
	export class ReleaseAssetResult {
	    name: string;
	    success: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ReleaseAssetResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.success = source["success"];
	        this.message = source["message"];
	    }
	}
	export class ReleaseUploadRequest {
	    platform: string;
	    token: string;
	    owner: string;
	    repo: string;
	    tag: string;
	    name: string;
	    body: string;
	    files: string[];
	    prerelease: boolean;
	    draft: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReleaseUploadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.token = source["token"];
	        this.owner = source["owner"];
	        this.repo = source["repo"];
	        this.tag = source["tag"];
	        this.name = source["name"];
	        this.body = source["body"];
	        this.files = source["files"];
	        this.prerelease = source["prerelease"];
	        this.draft = source["draft"];
	    }
	}
	export class ReleaseUploadResponse {
	    success: boolean;
	    url: string;
	    message: string;
	    assets: ReleaseAssetResult[];
	
	    static createFrom(source: any = {}) {
	        return new ReleaseUploadResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.url = source["url"];
	        this.message = source["message"];
	        this.assets = this.convertValues(source["assets"], ReleaseAssetResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RenameRemoteRepoRequest {
	    platform: string;
	    token: string;
	    owner: string;
	    repo: string;
	    new_name: string;
	
	    static createFrom(source: any = {}) {
	        return new RenameRemoteRepoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.platform = source["platform"];
	        this.token = source["token"];
	        this.owner = source["owner"];
	        this.repo = source["repo"];
	        this.new_name = source["new_name"];
	    }
	}
	export class TagInfo {
	    name: string;
	    message: string;
	    hash: string;
	
	    static createFrom(source: any = {}) {
	        return new TagInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.message = source["message"];
	        this.hash = source["hash"];
	    }
	}

}

