import {Avatar, Card} from "antd";
import React from "react";
import {EditOutlined, EllipsisOutlined, SettingOutlined} from "@ant-design/icons";
import bg1 from "@/asserts/bg/wallet_bg_1.png"

const { Meta } = Card;

const WalletItem: React.FC = () => {

    return <Card
        style={{
            width: 300
        }}
        cover={
            <img
                draggable={false}
                alt="example"
                src={bg1}
            />
        }
        actions={[
            <SettingOutlined key="setting" />,
            <EditOutlined key="edit" />,
            <EllipsisOutlined key="ellipsis" />,
        ]}
    >
        <Meta
            avatar={<Avatar src="https://api.dicebear.com/7.x/miniavs/svg?seed=8" />}
            title="Card title"
            description="This is the description"
        />
    </Card>;
};

export default WalletItem;