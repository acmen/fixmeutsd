export namespace repo {
	
	export class TronConfEntity {
	    Id: number;
	    Title: string;
	    GrpcAddr: string;
	    Token: string;
	    Status: boolean;
	    Deleted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TronConfEntity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Title = source["Title"];
	        this.GrpcAddr = source["GrpcAddr"];
	        this.Token = source["Token"];
	        this.Status = source["Status"];
	        this.Deleted = source["Deleted"];
	    }
	}
	export class TronWalletInfoEntity {
	    Id: number;
	    Title: string;
	    Address: string;
	    WalletType: number;
	    Type: number;
	    Balance: number;
	    EnergyLimit: number;
	    EnergyUsed: number;
	    NetUsed: number;
	    NetLimit: number;
	    FreeNetUsed: number;
	    FreeNetLimit: number;
	    CreateTime: number;
	    Status: number;
	
	    static createFrom(source: any = {}) {
	        return new TronWalletInfoEntity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Id = source["Id"];
	        this.Title = source["Title"];
	        this.Address = source["Address"];
	        this.WalletType = source["WalletType"];
	        this.Type = source["Type"];
	        this.Balance = source["Balance"];
	        this.EnergyLimit = source["EnergyLimit"];
	        this.EnergyUsed = source["EnergyUsed"];
	        this.NetUsed = source["NetUsed"];
	        this.NetLimit = source["NetLimit"];
	        this.FreeNetUsed = source["FreeNetUsed"];
	        this.FreeNetLimit = source["FreeNetLimit"];
	        this.CreateTime = source["CreateTime"];
	        this.Status = source["Status"];
	    }
	}

}

