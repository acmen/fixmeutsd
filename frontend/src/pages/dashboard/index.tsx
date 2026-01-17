import React, {useEffect, useState} from "react";
import {ConfigInfo} from '../../wailsjs/go/tron/tronService'
import {repo} from "../../wailsjs/go/models";
import TronConfEntity = repo.TronConfEntity;

const Dashboard: React.FC = () => {

    const [conf, setConf] = useState<TronConfEntity | null>(null);
    const [loading, setLoading] = useState<boolean>(true);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const load = async () => {
            try {
                const res = await ConfigInfo();
                setConf(res);
            } catch (e: any) {
                setError(e?.message ?? String(e));
            } finally {
                setLoading(false);
            }
        };

        load();
    }, []); // 👈 只在首次进入时执行一次

    if (loading) return <div>Loading...</div>;
    if (error) return <div>Error: {error}</div>;

    return <div>{conf?.GrpcAddr}</div>;
};

export default Dashboard