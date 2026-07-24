export namespace battery {
	
	export class Info {
	    Present: boolean;
	    Status: string;
	    ModelName: string;
	    SerialNumber: string;
	    CapacityPct: number;
	    VoltageV: number;
	    CurrentA: number;
	    PowerW: number;
	    EnergyNowWh: number;
	    EnergyFullWh: number;
	    HealthPct: number;
	    CycleCount: number;
	    TimeRemaining: number;
	    ACOnline: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Present = source["Present"];
	        this.Status = source["Status"];
	        this.ModelName = source["ModelName"];
	        this.SerialNumber = source["SerialNumber"];
	        this.CapacityPct = source["CapacityPct"];
	        this.VoltageV = source["VoltageV"];
	        this.CurrentA = source["CurrentA"];
	        this.PowerW = source["PowerW"];
	        this.EnergyNowWh = source["EnergyNowWh"];
	        this.EnergyFullWh = source["EnergyFullWh"];
	        this.HealthPct = source["HealthPct"];
	        this.CycleCount = source["CycleCount"];
	        this.TimeRemaining = source["TimeRemaining"];
	        this.ACOnline = source["ACOnline"];
	    }
	}

}

