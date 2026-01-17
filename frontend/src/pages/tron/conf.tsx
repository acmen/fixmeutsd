import React, {useEffect, useState} from "react";
import {ConfigInfo, SaveConf} from "../../wailsjs/go/tron/tronService";
import {repo} from "../../wailsjs/go/models";
import TronConfEntity = repo.TronConfEntity;
import {Button, Form, Input, message, Switch} from "antd";

type TronConf = {
    id?: number;
    title: string;
    grpc_addr: string;
    token: string;
    status: boolean;
};

const TronConf: React.FC = () => {

    const [form] = Form.useForm<TronConf>();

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

    // 👇 conf 加载完成后，回填到表单
    useEffect(() => {
        if (!conf) return;

        form.setFieldsValue({
            title: conf.Title,
            grpc_addr: conf.GrpcAddr,
            token: conf.Token,
            status: conf.Status,
        });
    }, [conf, form]);

    const onFinish = async (values: TronConf) => {
        if (!conf) {
            // 理论上不该发生，但加保护避免空提交
            throw new Error("配置尚未加载完成，无法提交");
        }

        const payload: TronConfEntity = {
            ...conf, // ✅ 保留 id / 其他后端字段
            Title: values.title,
            GrpcAddr: values.grpc_addr,
            Token: values.token,
            Status: values.status,
        };

        await SaveConf(payload).then(() => {
            message.success("更新成功")
        });

        // ✅ 可选：让页面状态与提交结果一致
        setConf(payload);
    };


    if (loading) return <div>Loading...</div>;
    if (error) return <div>Error: {error}</div>;

    return <Form
        form={form}
        name="basic"
        labelCol={{ span: 8 }}
        wrapperCol={{ span: 16 }}
        style={{ maxWidth: 600 }}
        initialValues={{ remember: true }}
        onFinish={onFinish}
        autoComplete="off"
    >
        <Form.Item
            label="名称"
            name="title"
            rules={[{ required: true, message: '配置昵称' }]}
        >
            <Input />
        </Form.Item>

        <Form.Item
            label="grpc 地址"
            name="grpc_addr"
            rules={[{ required: true, message: 'grpc 地址不可为空' }]}
        >
            <Input />
        </Form.Item>
        <Form.Item
            label="token"
            name="token"
            rules={[{ required: true, message: 'token 不可为空' }]}
        >
            <Input />
        </Form.Item>

        <Form.Item
            label="状态"
            name="status"
            valuePropName="checked"
        >
            <Switch checkedChildren="开启" unCheckedChildren="关闭" />
        </Form.Item>
        <Form.Item label={null}>
            <Button type="primary" htmlType="submit">
                提交
            </Button>
        </Form.Item>
    </Form>;
};

export default TronConf