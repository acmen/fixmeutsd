import {Flex} from "antd";
import WalletItem from "./components/WalletItem";

export default function Index() {
    // return <Flex gap="middle" wrap="wrap" justify="space-between">
    //     <WalletItem/>
    //     <WalletItem/>
    //     <WalletItem/>
    //     <WalletItem/>
    //     <WalletItem/>
    //     <WalletItem/>
    //     <WalletItem/>
    // </Flex>;

    return (
        <div
            style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, 300px)',
                gap: 16,
                justifyContent: 'center',
            }}
        >
            <WalletItem />
            <WalletItem />
            <WalletItem />
            <WalletItem />
            <WalletItem />
            <WalletItem />
            <WalletItem />
            <WalletItem />
        </div>
    )
}