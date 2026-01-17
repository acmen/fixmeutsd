import React, { useMemo, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import {
    KeyOutlined,
    MenuFoldOutlined,
    MenuUnfoldOutlined,
    UploadOutlined,
    UserOutlined,
    VideoCameraOutlined,
} from '@ant-design/icons';
import { Button, Layout, Menu, theme } from 'antd';

import Router from './router'; // ✅ 用刚才的 router

const { Header, Sider, Content } = Layout;

const App: React.FC = () => {
    const [collapsed, setCollapsed] = useState(false);
    const {
        token: { colorBgContainer, borderRadiusLG },
    } = theme.useToken();

    const location = useLocation();
    const navigate = useNavigate();

    const menuItems = useMemo(
        () => [
            { key: '/dashboard', icon: <UserOutlined />, label: 'Dashboard' },
            { key: '/wallet', icon: <VideoCameraOutlined />, label: '钱包管理' },
            { key: '/tron/conf', icon: <KeyOutlined />, label: '波场配置' },
        ],
        []
    );

    const selectedKeys = useMemo(() => {
        const hit = menuItems.find((it) => location.pathname.startsWith(it.key));
        return hit ? [hit.key] : [];
    }, [location.pathname, menuItems]);

    return (
        <Layout style={{ minHeight: '100vh' }}>
            <Sider trigger={null} collapsible collapsed={collapsed}>
                <div style={{ height: 32, margin: 16, background: 'rgba(255,255,255,.2)' }} />
                <Menu
                    theme="dark"
                    mode="inline"
                    items={menuItems}
                    selectedKeys={selectedKeys}
                    onClick={({ key }) => navigate(key)}
                />
            </Sider>

            <Layout style={{ display: 'flex', flexDirection: 'column' }}>
                <Header style={{ padding: 0, background: colorBgContainer }}>
                    <Button
                        type="text"
                        icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                        onClick={() => setCollapsed(!collapsed)}
                        style={{ fontSize: 16, width: 64, height: 64 }}
                    />
                </Header>

                <Content
                    style={{
                        margin: '24px 16px',
                        padding: 24,
                        background: colorBgContainer,
                        borderRadius: borderRadiusLG,
                        flex: 1,
                        minHeight: 0,
                    }}
                >
                    <Router />
                </Content>
            </Layout>
        </Layout>
    );
};

export default App;
