import { Button, Modal, ModalBody, ModalHeader, InputGroup, Form, CloseButton } from "react-bootstrap";
import { selectedCoursesAtom, selectedSemesterAtom } from "../api/atoms";
import { useAtom } from "jotai";
import { useState } from "react";

export default function ICalModal(props: { isOpen: boolean; onHide: () => void }) {
    const selectedCourses = useAtom(selectedCoursesAtom)[0];
    const [selectedSemester] = useAtom(selectedSemesterAtom);
    const generateiCalURL = () => {
        const crnString: string = selectedCourses.map(obj => obj.crn).join(",");
        return `https://api.claretformun.com/claret.ics?semester=${selectedSemester?.id}&crns=${crnString}`;
    };
    
    const copyURL = () => {
        const url: string = generateiCalURL();
        navigator.clipboard.writeText(url);
        setIsCopied(true);
        setTimeout(() => {setIsCopied(false);}, 1000);
    };

    const [isCopied, setIsCopied] = useState(false);

    return (
        <Modal show={props.isOpen} onHide={() => props.onHide()} centered>
            <ModalHeader>
                Calendar subscription
                <CloseButton onClick={() => props.onHide()}/>
            </ModalHeader>
            <ModalBody>
                <InputGroup>
                    <Form.Control aria-label="Calendar subscription URL" value={generateiCalURL()}/>
                    <Button variant="outline-secondary" onClick={copyURL}>
                        {isCopied ? "Copied!" : "Copy"}
                    </Button>
                </InputGroup>
            </ModalBody>
        </Modal>
    );
}
