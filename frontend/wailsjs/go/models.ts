export namespace service {
	
	export class DashboardStats {
	    total_osbbs: number;
	    total_apartments: number;
	    total_owners: number;
	    total_users: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_osbbs = source["total_osbbs"];
	        this.total_apartments = source["total_apartments"];
	        this.total_owners = source["total_owners"];
	        this.total_users = source["total_users"];
	    }
	}
	export class SheetData {
	    name: string;
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new SheetData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.rows = source["rows"];
	    }
	}
	export class XLSXData {
	    file_name: string;
	    sheets: SheetData[];
	
	    static createFrom(source: any = {}) {
	        return new XLSXData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file_name = source["file_name"];
	        this.sheets = this.convertValues(source["sheets"], SheetData);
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

}

