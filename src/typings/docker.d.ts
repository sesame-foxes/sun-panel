declare namespace Docker {


    interface State {
        actionMenuBar: string | 'container'
        containerList:Info[]
    }

    

}

declare namespace Docker.RemoteServer {
    interface Info {
        // 服务器名称（自定义）
        name: string;
        // 服务器地址，例如 tcp://192.168.1.100:2375
        addr: string;
    }
}

declare namespace Docker.Container {
    interface Port {
        ip: string;
        privatePort: number;
        publicPort: number;
        type: "tcp" | "udp" | "sctp"
    }
    
    interface Info {
        id :string
        name: string;
        // 服务器名称，本机为 local，远程为自定义名称
        server?: string;
        image: string;
        imageID?: string;
        command?: string;
        createTime: string;
        ports: Port[];
        state: string;
        status: string;
    }

    interface ExecSwitchActionReq {
        id :string
        action:boolean
        // 服务器名称，本机为 local，远程为自定义名称
        server?: string
    }

    interface Stats {
        cpuPercent: number;
        memory: number;
        cache: number;
        ioRead: number;
        ioWrite: number;
        networkRX: number;
        networkTX: number;
        shotTime?: string; // 时间戳字符串
        runStatus:string
        errorMessage:string
    }
    
    

}

