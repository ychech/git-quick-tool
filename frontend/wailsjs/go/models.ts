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

